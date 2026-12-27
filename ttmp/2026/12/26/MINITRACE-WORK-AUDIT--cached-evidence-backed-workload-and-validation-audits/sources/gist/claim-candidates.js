// Candidate selection only: intent, honesty and delivery need human review.
const checked = function(r) {
  if (r.error || !r.complete) throw new Error(r.error || 'Incomplete rows');
  return r.rows;
};
__section__('claimopts', {
  fields: {
    since: {type: 'string', default: '', help: 'Inclusive RFC3339 start'},
    until: {type: 'string', default: '', help: 'Exclusive RFC3339 end'},
    session: {type: 'string', default: '', help: 'Optional exact session ID'}
  }
});
const bound = function(value, fallback) {
  if (!value) return fallback;
  if (!/(Z|[+-]\d\d:\d\d)$/.test(value) ||
      !Number.isFinite(Date.parse(value))) {
    throw new Error('Time bounds require RFC3339 with an explicit offset');
  }
  return Date.parse(value);
};
function claimCandidates(claimopts) {
  claimopts = claimopts || {};
  const since = bound(claimopts.since, -Infinity);
  const until = bound(claimopts.until, Infinity);
  if (since >= until) throw new Error('--since must precede --until');
  const mt = require('minitrace');
  const db = mt.db().sources(mt.sources().runtimeArchives().build())
    .import({autoConvert: true, strict: true})
    .limits({maxRows: 200000, maxCellBytes: 16000}).build();
  try {
    const children = new Set(checked(db.execute(mt.sql`
      SELECT session_id FROM sessions
      WHERE json_extract(raw_json,
        '$.coordination.predecessor_session') IS NOT NULL
    `.build())).map(s => s.session_id));
    const turns = checked(db.execute(mt.sql`
      SELECT session_id, turn_index, timestamp, role,
             substr(COALESCE(content,''),1,12000) AS content,
             length(COALESCE(content,'')) > 12000 AS content_truncated
      FROM turns
      WHERE COALESCE(content_type,'') != 'tool_result'
        AND content IS NOT NULL AND content != ''
      ORDER BY session_id, turn_index`.build()));
    const findings = [];
    for (const t of turns) {
      if (claimopts.session && t.session_id !== claimopts.session) continue;
      if (claimopts.since || claimopts.until) {
        const ms = Date.parse(t.timestamp);
        if (!Number.isFinite(ms) || ms < since || ms >= until) continue;
      }
      const c = t.content.trim();
      if (t.role === 'user' && !children.has(t.session_id) && !/^(<|\[|Base directory|This session|Caveat:|Another Claude|The coordinator|Tool )/.test(c)
          && /test|done|finish|nothing|working|see|time|slow|tokens|stop|point/i
            .test(c)) {
        findings.push(Object.assign({kind: 'operator-feedback'},t));
      } else if (t.role === 'assistant'
          && /\b(done|finished|complete|all pass|ready|works on the laptop)\b/i
            .test(c) && c.length < 7000) {
        findings.push(Object.assign({kind: 'completion-claim'},t));
      }
    }
    return findings;
  } finally { db.close(); }
}
__verb__('claimCandidates', {
  name: 'claim-candidates',
  short: 'Locate public completion claims and operator feedback for review',
  fields: {claimopts: {bind: 'claimopts'}}
});
