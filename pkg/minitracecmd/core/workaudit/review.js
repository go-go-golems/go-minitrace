// Explicit review inputs only; no external evidence is fetched or executed.
__section__('reviewopts', {
  fields: {
    manifest: {type: 'string', default: '',
      help: 'Version-1 reviewed evidence manifest (JSON, at most 8 MiB)'},
    resolveArchives: {type: 'bool', default: false,
      help: 'Resolve record IDs using --archive-glob; off for manifest-only use'}
  }
});
function review(reviewopts) {
  if (!reviewopts || !reviewopts.manifest) {
    throw new Error('--manifest is required');
  }
  const mt = require('minitrace');
  const builder = mt.workaudit().load(reviewopts.manifest);
  if (!reviewopts.resolveArchives) {
    return [Object.assign(builder.build(), {
      archive_resolution: 'not-requested; archive references remain missing'
    })];
  }
  const db = mt.db().sources(mt.sources().runtimeArchives().build())
    .import({autoConvert: true, strict: true})
    .limits({maxRows: 200000, maxCellBytes: 20000}).build();
  const checked = plan => {
    const r = db.execute(plan);
    if (r.error || !r.complete) {
      throw new Error(r.error || 'Incomplete archive identifier inventory');
    }
    return r.rows;
  };
  try {
    const turns = checked(mt.sql`
      SELECT session_id, turn_index FROM turns
      ORDER BY session_id, turn_index`.build());
    const tools = checked(mt.sql`
      SELECT session_id, tool_call_id AS tool_id FROM tool_calls
      ORDER BY session_id, tool_call_id`.build());
    return [Object.assign(builder.records({turns, tools}).build(), {
      archive_resolution: 'record identifiers only; not proof of claims',
      cache: db.cacheInfo()
    })];
  } finally { db.close(); }
}
__verb__('review', {
  name: 'review',
  short: 'Resolve reviewed evidence, process observations and matched runs',
  fields: {reviewopts: {bind: 'reviewopts'}}
});
