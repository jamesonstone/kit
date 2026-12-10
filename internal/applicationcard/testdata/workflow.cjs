const assert = require('node:assert/strict');
const fs = require('node:fs');
const path = require('node:path');
const test = require('node:test');

const [snapshot, publish, original, updated] = JSON.parse(fs.readFileSync(0, 'utf8'));
const AsyncFunction = Object.getPrototypeOf(async function () {}).constructor;
const execute = script => new AsyncFunction('github', 'context', 'core', 'require', script);
const base = 'a'.repeat(40);
const nextBase = 'b'.repeat(40);
const proposalBranch = sha => 'kit/readme-application-card-' + sha;
const defaultBranch = 'trunk';

function fixture(t, readme = original) {
  const scratch = fs.mkdtempSync(path.join(process.env.RUNNER_TEMP, 'fixture-'));
  const env = { ...process.env };
  t.after(() => {
    process.env = env;
    fs.rmSync(scratch, { recursive: true, force: true });
  });
  Object.assign(process.env, {
    RUNNER_TEMP: scratch,
    OWNED_REPOSITORY: 'example/widget',
  });

  const repository = { full_name: 'example/widget', default_branch: defaultBranch };
  const context = {
    repo: { owner: 'example', repo: 'widget' },
    eventName: 'workflow_dispatch',
    ref: 'refs/heads/' + defaultBranch,
    sha: base,
  };
  const calls = [];
  const outputs = {};
  const core = {
    setOutput: (key, value) => { outputs[key] = value; },
    info: () => {}, notice: () => {}, warning: () => {},
  };
  const tree = [
    { path: '.kit.yaml', type: 'blob', mode: '100644' },
    { path: 'README.md', type: 'blob', mode: '100644', sha: 'before', size: readme.length },
  ];
  let defaultHead = base;
  const refs = new Map();
  const commits = new Map();
  const proposals = [];
  let proposalContent;
  let failPull;
  const data = value => ({ data: value });
  const github = {
    paginate: {
      iterator: async function* (list, args) {
        yield list(args);
      },
    },
    graphql: (_, { input }) => {
      calls.push('commit');
      const head = proposalBranch(defaultHead);
      assert.deepEqual(input.branch, { repositoryNameWithOwner: 'example/widget', branchName: head });
      assert.equal(input.expectedHeadOid, refs.get(head));
      assert.deepEqual(input.fileChanges.additions.map(file => file.path), [tree[1]?.path ?? 'README.md']);
      proposalContent = Buffer.from(input.fileChanges.additions[0].contents, 'base64').toString();
      const oid = 'proposal-for-' + defaultHead;
      refs.set(head, oid);
      commits.set(oid, { parent: defaultHead, content: proposalContent });
      return { createCommitOnBranch: { commit: { oid } } };
    },
    rest: {
      repos: {
        get: () => data(repository),
        getCommit: ({ ref }) => {
          const commit = commits.get(ref);
          assert.ok(commit);
          return data({ parents: [{ sha: commit.parent }], files: [{ filename: tree[1]?.path ?? 'README.md', status: 'modified', sha: ref }] });
        },
      },
      git: {
        getRef: ({ ref }) => {
          if (ref === 'heads/' + defaultBranch) return data({ object: { sha: defaultHead } });
          assert.equal(ref, 'heads/' + proposalBranch(defaultHead));
          const sha = refs.get(ref.slice('heads/'.length));
          if (sha) return data({ object: { sha } });
          throw Object.assign(new Error('missing'), { status: 404 });
        },
        createRef: ({ ref, sha }) => {
          calls.push('branch');
          const head = proposalBranch(defaultHead);
          assert.equal(ref, 'refs/heads/' + head);
          assert.equal(sha, defaultHead);
          assert.ok(!refs.has(head));
          refs.set(head, sha);
          return data({ object: { sha } });
        },
        getCommit: () => data({ tree: { sha: 'tree' } }),
        getTree: () => data({ tree }),
        getBlob: ({ file_sha }) => data({
          encoding: 'base64',
          content: Buffer.from(file_sha === 'before' ? readme : commits.get(file_sha).content).toString('base64'),
        }),
      },
      pulls: {
        list: ({ head: candidate, base: candidateBase, state }) => {
          assert.equal(candidateBase, defaultBranch);
          if (candidate) {
            assert.equal(candidate, 'example:' + proposalBranch(defaultHead));
            assert.equal(state, 'all');
            return data(proposals.filter(proposal => 'example:' + proposal.head.ref === candidate));
          }
          assert.equal(state, 'open');
          return data(proposals.filter(proposal => proposal.state === 'open'));
        },
        create: ({ head: candidate, base: candidateBase }) => {
          calls.push('pull');
          if (failPull) throw new Error('simulated PR failure');
          assert.equal(candidate, proposalBranch(defaultHead));
          assert.equal(candidateBase, defaultBranch);
          const proposal = {
            head: { ref: candidate, repo: repository },
            state: 'open',
            html_url: 'https://github.com/example/widget/pull/' + (proposals.length + 1),
          };
          proposals.push(proposal);
          return data(proposal);
        },
      },
    },
  };
  return {
    calls,
    context,
    repository,
    tree,
    proposed: () => proposalContent,
    advance: () => { defaultHead = nextBase; },
    close: () => { proposals.at(-1).state = 'closed'; },
    branches: () => [...refs.keys()],
    failPull: value => { failPull = value; },
    snapshot: async () => {
      delete outputs.directory;
      await execute(snapshot)(github, context, core, require);
      return outputs.directory;
    },
    publish: async content => {
      Object.assign(process.env, { CARD_DIRECTORY: outputs.directory, CARD_BASE: outputs.base, CARD_SHA: outputs.sha, CARD_FILENAME: outputs.filename });
      fs.writeFileSync(path.join(outputs.directory, 'README.md'), content);
      return execute(publish)(github, context, core, require);
    },
  };
}

test('existing card is a no-op', async t => {
  const f = fixture(t, updated);
  assert.ok(await f.snapshot());
  await f.publish(updated);
  assert.deepEqual(f.calls, []);
});

test('missing card proposes a one-file additive pull request and reuses it', async t => {
  const f = fixture(t);
  assert.ok(await f.snapshot());
  await f.publish(updated);
  assert.deepEqual(f.calls, ['branch', 'commit', 'pull']);
  assert.equal(f.proposed(), updated);
  assert.ok(f.proposed().includes('## Commands\r\n\r\nRun the fixture.\r\n'));
  assert.equal(await f.snapshot(), undefined);
  assert.deepEqual(f.calls, ['branch', 'commit', 'pull']);
});

test('a failed PR request reuses the exact prepared commit', async t => {
  const f = fixture(t);
  assert.ok(await f.snapshot());
  f.failPull(true);
  await assert.rejects(f.publish(updated), /simulated PR failure/);
  assert.ok(await f.snapshot());
  f.failPull(false);
  await f.publish(updated);
  assert.deepEqual(f.calls, ['branch', 'commit', 'pull', 'pull']);
});

test('a new default-branch SHA can proceed after a failed PR request', async t => {
  const f = fixture(t);
  assert.ok(await f.snapshot());
  f.failPull(true);
  await assert.rejects(f.publish(updated), /simulated PR failure/);
  f.advance();
  f.context.sha = nextBase;
  assert.ok(await f.snapshot());
  f.failPull(false);
  await f.publish(updated);
  assert.deepEqual(f.calls, ['branch', 'commit', 'pull', 'branch', 'commit', 'pull']);
  assert.deepEqual(f.branches(), [proposalBranch(base), proposalBranch(nextBase)]);
});

test('a new base reuses an open proposal but is not blocked by a closed one', async t => {
  const f = fixture(t);
  assert.ok(await f.snapshot());
  await f.publish(updated);
  f.advance();
  f.context.sha = nextBase;
  assert.ok(await f.snapshot());
  await f.publish(updated);
  assert.deepEqual(f.calls, ['branch', 'commit', 'pull']);

  f.close();
  assert.ok(await f.snapshot());
  await f.publish(updated);
  assert.deepEqual(f.calls, ['branch', 'commit', 'pull', 'branch', 'commit', 'pull']);
  f.close();
  assert.equal(await f.snapshot(), undefined);
});

test('requires owned default-branch state, regular files, and an additive edit', async t => {
  const f = fixture(t);
  f.context.eventName = 'pull_request';
  assert.equal(await f.snapshot(), undefined);
  f.context.eventName = 'workflow_dispatch';
  process.env.OWNED_REPOSITORY = 'example/other';
  assert.equal(await f.snapshot(), undefined);
  process.env.OWNED_REPOSITORY = 'example/widget';
  f.context.ref = 'refs/heads/Trunk';
  assert.equal(await f.snapshot(), undefined);
  f.context.ref = 'refs/heads/' + defaultBranch;
  f.repository.fork = true;
  assert.equal(await f.snapshot(), undefined);
  f.repository.fork = false;
  f.tree[1].mode = '120000';
  assert.equal(await f.snapshot(), undefined);
  f.tree[1].mode = '100644';
  assert.ok(await f.snapshot());
  await assert.rejects(f.publish(updated.replace('Run the fixture.', 'Run another program.')), /single README insertion/);
  f.advance();
  await f.publish(updated);
  assert.deepEqual(f.calls, []);
});

test('preserves an existing README filename and skips ambiguous capitalization variants', async t => {
  const f = fixture(t);
  f.tree[1].path = 'readme.md';
  f.tree.push({ ...f.tree[1], path: 'README.md' });
  assert.equal(await f.snapshot(), undefined);
  f.tree.pop();
  assert.ok(await f.snapshot());
  await f.publish(updated);
  assert.deepEqual(f.calls, ['branch', 'commit', 'pull']);
});
