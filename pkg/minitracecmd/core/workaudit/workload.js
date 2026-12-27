// workaudit workload: usage identity, tool-purpose and interval accounting.
// Native Claude message IDs are preferred; old archives use a disclosed
// adjacent-usage heuristic. Reconvert for exact accounting.
const rows = function(db, plan) {
  const r = db.execute(plan);
  if (r.error || !r.complete) {
    throw new Error(r.error || 'Incomplete evidence query');
  }
  return r.rows;
};
const fresh = function() {
  return {calls: 0, input: 0, output: 0, cache_read: 0,
    cache_creation: 0, weighted: 0};
};
const add = function(a, c, factor) {
  factor = factor == null ? 1 : factor;
  a.calls += factor;
  for (const k of ['input', 'output', 'cache_read', 'cache_creation']) {
    a[k] += (c[k] || 0) * factor;
  }
  // Input-equivalent sensitivity index, NOT dollars or subscription spend.
  a.weighted = a.input + 5 * a.output + 0.1 * a.cache_read
    + 1.25 * a.cache_creation;
};
const unionMs = function(intervals) {
  const xs = intervals.filter(x => x[1] > x[0])
    .sort((a, b) => a[0] - b[0]);
  let total = 0, start = null, end = null;
  for (const x of xs) {
    if (start == null) { start = x[0]; end = x[1]; }
    else if (x[0] <= end) { end = Math.max(end, x[1]); }
    else { total += end - start; start = x[0]; end = x[1]; }
  }
  return total + (start == null ? 0 : end - start);
};
const purpose = function(c, patterns) {
  patterns = patterns || {};
  const name = (c.tool_name || '').toLowerCase();
  const command = c.command || '';
  const path = c.file_path || '';
  if (/taskoutput|taskget|tasklist|sendmessage|agent|taskcreate|taskupdate/
      .test(name)) return 'coordination';
  if (/^(write|edit|multiedit)$/.test(name)) {
    return /(^|\/)(ttmp|notes|docs)\/|\.md$|book\/src\//.test(path)
      ? 'documentation-write' : 'implementation-write';
  }
  if (/read|grep|glob|search|fetch/.test(name)) return 'inspection';
  if (name !== 'bash') return 'other';
  // Do not label script authoring as test execution just because its text
  // contains a runner. Mixed shell commands remain candidates for review.
  if (/cat\s*>|<<\s*['"]?(PY|EOF|JS)|write_text\(/.test(command)) {
    return 'script-or-document-authoring';
  }
  // pgrep/grep mentions of runners are not executions. Exclude individual
  // inspection segments before detecting test runners; keep remote wrappers.
  const executable = command.split(/[;\n]/).filter(part =>
    !/^\s*(pgrep|grep|rg|sed|cat|head|tail|echo|printf)\b/.test(part)
  ).join(';');
  if (/remarquee|docmgr|git\s+(add|commit|push|merge|cherry-pick)/
      .test(command)) return 'publication-and-integration';
  if (/\bpytest\b|\bctest\b|\bgo test\b|\b(?:npm|pnpm|yarn|cargo) test\b|\bmake (?:test|check)\b|\bpython3? -m (?:pytest|unittest)\b/
      .test(executable) || (patterns.validation &&
        patterns.validation.test(executable))) return 'validation';
  if (/\b(build\.sh|make|ninja|cmake)\b|\b(?:go|cargo|npm|pnpm) build\b/
      .test(executable) || (patterns.build &&
        patterns.build.test(executable))) return 'build';
  if (/\bsleep\s+\d|tail\s|pgrep|ps\s|systemctl.*status/
      .test(command)) return 'waiting-and-monitoring';
  if (/\bcurl\b|\bwget\b|\b(?:kubectl|docker) (?:exec|run|apply)\b/
      .test(executable)) return 'service-operation';
  if (/\b(cat|sed|rg|grep|find|ls|head|git (show|diff|log|status))\b/
      .test(command)) return 'inspection';
  return 'other-shell';
};

__section__('auditopts', {
  fields: {
    since: {type: 'string', default: '',
      help: 'Inclusive RFC3339 response/tool start; omit for all history'},
    until: {type: 'string', default: '',
      help: 'Exclusive RFC3339 response/tool start; omit for all history'},
    ticketPattern: {type: 'string', default: '\\b[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+\\b',
      help: 'Regex for ticket-like references in tool paths/commands'},
    validationPattern: {type: 'string', default: '',
      help: 'Additional regex for project-specific validation commands'},
    buildPattern: {type: 'string', default: '',
      help: 'Additional regex for project-specific build commands'},
    profileFile: {type: 'string', default: '',
      help: 'Version-1 manifest with named RE2 profile for Bash commands'}
  }
});
const timeBound = function(value, fallback) {
  if (!value) return fallback;
  if (!/(Z|[+-]\d\d:\d\d)$/.test(value) ||
      !Number.isFinite(Date.parse(value))) {
    throw new Error('Time bounds must be RFC3339 with an explicit offset');
  }
  return Date.parse(value);
};

function workload(auditopts) {
  auditopts = auditopts || {};
  const since = timeBound(auditopts.since, -Infinity);
  const until = timeBound(auditopts.until, Infinity);
  if (since >= until) throw new Error('--since must precede --until');
  const inWindow = t => {
    if (!auditopts.since && !auditopts.until) return true;
    const ms = Date.parse(t);
    return Number.isFinite(ms) && since <= ms && ms < until;
  };
  const patterns = {
    ticket: new RegExp(auditopts.ticketPattern ||
      '\\b[A-Z][A-Z0-9]*(?:-[A-Z0-9]+)+\\b', 'g'),
    validation: auditopts.validationPattern
      ? new RegExp(auditopts.validationPattern) : null,
    build: auditopts.buildPattern ? new RegExp(auditopts.buildPattern) : null
  };
  const mt = require('minitrace');
  const db = mt.db().sources(mt.sources().runtimeArchives().build())
    .import({autoConvert: true, strict: true})
    .limits({maxRows: 200000, maxCellBytes: 20000}).build();
  try {
    const sessions = rows(db, mt.sql`
      SELECT session_id, title, model,
             json_extract(raw_json, '$.coordination.predecessor_session')
               AS parent
      FROM sessions ORDER BY session_id`.build());
    const turns = rows(db, mt.sql`
      SELECT session_id, turn_index, timestamp, model,
             COALESCE(input_tokens,0) AS input,
             COALESCE(output_tokens,0) AS output,
             COALESCE(cache_read_tokens,0) AS cache_read,
             COALESCE(cache_creation_tokens,0) AS cache_creation,
             json_extract(raw_json,
               '$.framework_metadata.message_id') AS message_id,
             json_extract(raw_json,
               '$.framework_metadata.reasoning_effort') AS effort
      FROM turns WHERE role = 'assistant'
      ORDER BY session_id, turn_index`.build());
    const tools = rows(db, mt.sql`
      SELECT session_id, tool_call_id, emitting_turn_index AS turn_index,
             timestamp, tool_name, operation_type, file_path,
             substr(COALESCE(command,''),1,12000) AS command,
             length(COALESCE(command,'')) > 12000 AS command_truncated,
             duration_ms, success, outcome_reason,
             substr(COALESCE(result,''),1,600) AS result_preview
      FROM tool_calls ORDER BY session_id, timestamp`.build());
    const users = rows(db, mt.sql`
      SELECT session_id, turn_index, timestamp,
             substr(content,1,1000) AS content
      FROM turns WHERE role = 'user'
        AND COALESCE(content_type,'') != 'tool_result'
      ORDER BY session_id, turn_index`.build());
    let profileResult = null;
    const profileLabels = new Map();
    if (auditopts.profileFile) {
      const commands = [];
      for (let i = 0; i < tools.length; i++) {
        const t = tools[i];
        if (inWindow(t.timestamp) &&
            (t.tool_name || '').toLowerCase() === 'bash') {
          commands.push({id: String(i), command: t.command || '',
            truncated: Boolean(t.command_truncated)});
        }
      }
      profileResult = mt.workaudit().load(auditopts.profileFile)
        .commands(commands).build();
      if (!profileResult.provenance.profile_declared) {
        throw new Error('Profile file needs an explicit profile');
      }
      // Reflected Go rows do not have stable JS object identity; use ordinal.
      profileResult.classifications.forEach(label => {
        profileLabels.set(label.id, label.category);
      });
    }
    const bySession = {};
    for (const s of sessions) {
      bySession[s.session_id] = {session_id: s.session_id, title: s.title,
        parent: s.parent, tokens: fresh(), tool_count: 0,
        purposes: {}, ticket_paths: {}, instructions: [], intervals: []};
    }
    for (const u of users) {
      if (!inWindow(u.timestamp)) continue;
      const c = (u.content || '').trim();
      if (!c || /^(<|\[|Base directory|This session|Caveat:|Tool )/.test(c)) {
        continue;
      }
      const s = bySession[u.session_id];
      if (s.instructions.length < 6) s.instructions.push(u);
    }
    const calls = new Map(), turnCall = {}, last = {};
    let exactRows = 0, heuristicRows = 0, missingTimestamps = 0;
    const naive = fresh();
    for (const t of turns) {
      if (!t.timestamp) missingTimestamps++;
      if (inWindow(t.timestamp)) add(naive, t);
      let key = t.message_id ? t.model + ':' + t.message_id : null;
      if (key) { if (inWindow(t.timestamp)) exactRows++; }
      else {
        if (inWindow(t.timestamp)) heuristicRows++;
        const tuple = [t.input,t.output,t.cache_read,t.cache_creation].join('|');
        const l = last[t.session_id];
        key = l && l.tuple === tuple && t.turn_index-l.turn <= 3
          ? l.key : t.session_id + ':' + t.turn_index;
        last[t.session_id] = {key, tuple, turn: t.turn_index};
      }
      if (!calls.has(key)) {
        calls.set(key, Object.assign({}, t, {key, purposes: new Set()}));
      } else {
        const c = calls.get(key);
        if (Date.parse(t.timestamp) < Date.parse(c.timestamp)) {
          c.timestamp = t.timestamp;
        }
        if (c.effort !== t.effort) c.effort = 'conflicting';
        for (const k of ['input','output','cache_read','cache_creation']) {
          c[k] = Math.max(c[k],t[k]);
        }
      }
      turnCall[t.session_id + ':' + t.turn_index] = calls.get(key);
    }
    const toolStats = {}, intervals = {}, repeats = {}, longest = [];
    const seenTools = new Set();
    for (let toolIndex = 0; toolIndex < tools.length; toolIndex++) {
      const t = tools[toolIndex];
      if (!inWindow(t.timestamp)) continue;
      if (seenTools.has(t.tool_call_id)) continue;
      seenTools.add(t.tool_call_id);
      const s = bySession[t.session_id];
      const p = profileResult && (t.tool_name || '').toLowerCase() === 'bash'
        ? profileLabels.get(String(toolIndex)) : purpose(t, patterns);
      s.tool_count++;
      s.purposes[p] = (s.purposes[p] || 0) + 1;
      const call = turnCall[t.session_id + ':' + t.turn_index];
      if (call) call.purposes.add(p);
      // Tickets from paths/commands only, never entire tool write contents.
      const hits = (t.file_path + ' ' + t.command)
        .match(patterns.ticket) || [];
      for (const ticket of new Set(hits)) {
        s.ticket_paths[ticket] = (s.ticket_paths[ticket] || 0) + 1;
      }
      const stat = toolStats[p] || (toolStats[p] = {
        calls: 0, measured: 0, unknown_duration: 0, failed_flags: 0,
        blocked: 0, elapsed_hours: 0});
      stat.calls++;
      if (t.success === false || t.success === 0) stat.failed_flags++;
      if (/^(hook_blocked|classifier_denied|permission_denied|classifier_no_verdict|user_rejected|tool_use_error|harness_blocked)$/.test(t.outcome_reason || '')) {
        stat.blocked++; continue;
      }
      if (t.duration_ms == null || t.duration_ms < 0) {
        stat.unknown_duration++; continue;
      }
      stat.measured++;
      const start = Date.parse(t.timestamp);
      const duration = Number.isFinite(start)
        ? Math.max(0, Math.min(start + t.duration_ms, until) - start)
        : t.duration_ms;
      stat.elapsed_hours += duration / 3600000;
      if (Number.isFinite(start)) {
        const interval = [start, start + duration];
        (intervals[p] || (intervals[p] = [])).push(interval);
        s.intervals.push(interval);
      }
      if (p === 'validation') {
        longest.push(Object.assign({}, t, {purpose: p}));
        const key = t.command.trim();
        const r = repeats[key] || (repeats[key] = {
          command: key, calls: 0, elapsed_hours: 0, sessions: new Set()});
        r.calls++; r.elapsed_hours += duration / 3600000;
        r.sessions.add(t.session_id);
      }
    }
    const totals = fresh(), effort = {}, category = {}, model = {};
    const effortBySession = {}, effortCategory = {}, hourly = {};
    for (const c of calls.values()) {
      if (!inWindow(c.timestamp)) continue;
      add(totals,c); add(bySession[c.session_id].tokens,c);
      const e = c.effort || 'unknown';
      add(effort[e] || (effort[e] = fresh()), c);
      const se = c.session_id + ':' + e;
      add(effortBySession[se] || (effortBySession[se] = fresh()), c);
      const hour = Number.isFinite(Date.parse(c.timestamp))
        ? new Date(c.timestamp).toISOString().slice(0,13) : 'unknown';
      add(hourly[hour] || (hourly[hour] = fresh()), c);
      add(model[c.model] || (model[c.model] = fresh()), c);
      const ps = c.purposes.size ? Array.from(c.purposes) : ['no-tool-response'];
      for (const p of ps) {
        add(category[p] || (category[p] = fresh()), c, 1 / ps.length);
        const ep = e + ':' + p;
        add(effortCategory[ep] || (effortCategory[ep] = fresh()),
          c, 1 / ps.length);
      }
    }
    for (const s of Object.values(bySession)) {
      s.tool_union_hours = unionMs(s.intervals) / 3600000;
      delete s.intervals;
      s.ticket_paths = Object.entries(s.ticket_paths)
        .sort((a,b) => b[1]-a[1]).slice(0,12);
    }
    for (const p of Object.keys(toolStats)) {
      toolStats[p].union_hours = unionMs(intervals[p] || []) / 3600000;
    }
    const repeatRows = Object.values(repeats).filter(r => r.calls > 1)
      .sort((a,b) => b.elapsed_hours-a.elapsed_hours).slice(0,40)
      .map(r => Object.assign({}, r, {sessions: Array.from(r.sessions)}));
    const ci = db.cacheInfo();
    return [{scope: 'accounting',
      cache: {mode: ci.mode, hit: ci.hit, path: ci.path,
        performance: ci.performance},
      window: {since: auditopts.since || null, until: auditopts.until || null,
        response_rule: 'first observed record; full response usage',
        tool_rule: 'emitted in window; duration clipped at end'},
      classification: {
        profile: profileResult ? profileResult.profile : null,
        profile_provenance: profileResult ? profileResult.provenance : null,
        profile_truncated: profileResult
          ? profileResult.classifications.filter(c => c.truncated).length : 0,
        profile_ambiguities: profileResult
          ? profileResult.classifications.filter(c => c.ambiguous).length : 0,
        ticket_pattern: patterns.ticket.source,
        validation_pattern: auditopts.validationPattern || null,
        build_pattern: auditopts.buildPattern || null,
        weight_model: {input: 1, output: 5, cache_read: 0.1,
          cache_creation: 1.25}
      },
      caveats: ['Purpose labels and ticket matches are heuristic.',
        'Tool elapsed time includes waits, not just CPU execution.',
        'Repeated commands are review candidates, not proof of waste.',
        'Weighted usage is an input-equivalent index, not billed dollars.'],
      totals, naive, exactRows, heuristicRows, missingTimestamps,
      model, effort, effortBySession, effortCategory, hourly,
      category, toolStats,
      all_tool_union_hours: unionMs(Object.values(intervals).flat()) / 3600000,
      sessions: Object.values(bySession)
        .filter(s => s.tokens.calls || s.tool_count)
        .sort((a,b) => b.tokens.weighted-a.tokens.weighted),
      longest_validation: longest.sort((a,b) => b.duration_ms-a.duration_ms)
        .slice(0,40), repeated_validation: repeatRows}];
  } finally { db.close(); }
}

__verb__('workload', {
  name: 'workload',
  short: 'Account for API identities, effort, task lanes and validation waits',
  fields: {auditopts: {bind: 'auditopts'}}
});
