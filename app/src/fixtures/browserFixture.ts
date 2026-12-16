// A browser fixture, not an implementation of the Rust backend. It never
// invokes native APIs, network, persistent storage, filesystem, or processes.
const timestamp = 1700000000000;
let navigatorWidth = 285;
let changeReviewMode = "unified";
let pullRequestFilters = { state: "open", author: "", draft: "ready", sort: "recentlyUpdated" };
let nextPrBrowserId = 1;
const prBrowsers = new Map();
const prPending = new Map();
const prManagedCheckouts = new Set();
let nextPrToken = 1;

function prBrowserSnapshot(state) {
  return { ...state, candidates: state.candidates.filter(item => state.scope === "all" || item.hasEligibleTickets) };
}
const changeReviewVisibleLayers = [];
const viewedReviewFiles = new Map();
const changeReviewRules = new Map();
const changeReviewOverrides = new Map();
let defaultModel = { providerId: "fixture", id: "model" };
const createdWorkspaceTickets = [];
const ticketLabelOverrides = new Map();
const ticketStatusOverrides = new Map();
let ticketSessionSequence = 0;
let portSelection =
  "3000-3010,4200,4321,5000-5010,5173-5180,5432,6379,8000-8010,8080-8090,9229,27017";
let fixtureListeners = [
  {
    pid: 18432,
    identity: "fixture-node-18432",
    name: "node",
    owner: "derekhawker",
    addresses: ["127.0.0.1:3000"],
    ports: [3000],
    cwd: "/fixture/repository",
    command: "node ./node_modules/.bin/vite --host 127.0.0.1",
    startTime: "2026-10-30 09:14:22",
  },
  {
    pid: 18607,
    identity: "fixture-node-18607",
    name: "node",
    owner: "derekhawker",
    addresses: ["127.0.0.1:5173", "[::1]:5173"],
    ports: [5173],
    cwd: "/fixture/repository",
    command: "node ./node_modules/vite/bin/vite.js",
    startTime: "2026-10-30 09:18:05",
  },
  {
    pid: 912,
    identity: "fixture-postgres-912",
    name: "postgres",
    owner: "postgres",
    addresses: ["127.0.0.1:5432"],
    ports: [5432],
    cwd: "/var/lib/postgresql",
    command: "postgres -D /var/lib/postgresql/data",
    startTime: "2026-10-29 16:42:11",
  },
];
const makeWorkspace = (id, name) => ({
  id,
  name,
  slug: id,
  description: "Fixture workspace",
  homePath: `/fixture/${id}`,
  kind: "regular",
  status: "active",
  createdAt: timestamp,
  completedAt: null,
});
const makeSession = (workspace) => ({
  openCodeSessionId: `session-${workspace.id}`,
  owner: { owner_type: "workspace", owner_id: workspace.id },
  directory: workspace.homePath,
  lastKnownStatus: "running",
  createdAt: timestamp,
  updatedAt: timestamp,
  eventCursor: null,
  reconciliationStatus: "current",
  reconciliationUncertain: false,
  pendingInputJson: null,
  selectedModel: null,
});
const example = makeWorkspace("fixture-workspace", "Example Workspace");
const prCandidates = [
  { workspace: example, repositoryId: "fixture-repo", repositoryNameWithOwner: "example/project", recent: true },
  { workspace: makeWorkspace("fixture-older-workspace", "Older Workspace"), repositoryId: "fixture-older-repo", repositoryNameWithOwner: "example/older", recent: false },
].map(({ recent, ...candidate }) => ({ ...candidate, tickets: [{ filename: "example.md", title: "Example ticket", status: "draft", hasWorkSession: false, opencodeStatus: null, projectLabel: null, modifiedAt: timestamp, archived: false, recentlyCreated: recent }] }));
const fixturePullRequests = (candidate) => Array.from({ length: 6 }, (_, index) => ({
  number: index + 1,
  title: ["Improve navigation", "Update dependencies", "Draft new workflow", "Fix startup", "Add documentation", "Refine search"][index],
  url: `https://github.com/${candidate.repositoryNameWithOwner}/pull/${index + 1}`,
  state: ["OPEN", "OPEN", "OPEN", "CLOSED", "MERGED", "OPEN"][index],
  isDraft: index === 2,
  createdAt: `2026-01-0${index + 1}T00:00:00Z`,
  updatedAt: `2026-02-0${index + 1}T00:00:00Z`,
  author: { login: index % 2 ? "bob" : "alice" },
  baseRefName: "main", baseRefOid: "a".repeat(40), baseRepository: { nameWithOwner: candidate.repositoryNameWithOwner },
  headRefName: `fixture-${index + 1}`, headRefOid: "b".repeat(40), headRepository: { nameWithOwner: candidate.repositoryNameWithOwner },
}));
const repository = {
  id: "fixture-repo",
  name: "Example repository",
  repositoryPath: "/fixture/repository",
  repositoryIdentity: "fixture",
  purpose: "Example repository",
  purposeStatus: "ready",
  createdAt: timestamp,
  updatedAt: timestamp,
};
const workspaces = [example];
const sessions = [makeSession(example)];
const ticketSessions = new Map();
const seededQuickRequestId = "fixture-quick-seeded";
const seededQuickRequestSession = {
  ...makeSession({
    id: seededQuickRequestId,
    homePath: "/fixture/Quick Requests",
  }),
  owner: { owner_type: "task", owner_id: seededQuickRequestId },
};
const quickRequests = [
  {
    task: {
      id: seededQuickRequestId,
      workspaceId: "fixture-quick-requests",
      name: "Quick Request",
      slug: seededQuickRequestId,
      description: null,
      homePath: "/fixture/Quick Requests",
      status: "active",
      setupStatus: "ready",
      createdAt: timestamp,
      completedAt: null,
      quickRequest: {
        createdAt: timestamp,
        pinned: false,
        dismissedAt: null,
        expiresAt: null,
        expiredAt: null,
        promotedAt: null,
      },
      setupOperationId: null,
      setupSessionId: null,
      setupCancelledAt: null,
      setupCancellationDetail: null,
    },
    session: seededQuickRequestSession,
    prompt:
      "Review the Quick Requests page layout, verify that this long prompt wraps cleanly and clamps after three lines, then confirm the folder Open action and bulk-delete selection controls remain aligned and usable. ".repeat(
        5,
      ),
  },
];
sessions.push(seededQuickRequestSession);
// Opt-in stress data for browser layout checks; normal fixture flows stay small.
if (
  typeof window !== "undefined" &&
  new URLSearchParams(window.location.search).has("navigationOverflow")
) {
  for (let index = 1; index <= 30; index++) {
    workspaces.push(
      makeWorkspace(`overflow-workspace-${index}`, `Workspace ${index}`),
    );
    const id = `overflow-request-${index}`;
    quickRequests.push({
      ...quickRequests[0],
      task: {
        ...quickRequests[0].task,
        id,
        slug: id,
        name: `Quick Request ${index}`,
        createdAt: Date.now(),
        quickRequest: {
          ...quickRequests[0].task.quickRequest,
          createdAt: Date.now(),
        },
      },
      prompt: `Review dependency update ${index} for compatibility and required migration work.`,
    });
  }
}
let nextWorkspace = 1;
let nextTool = 1;
let nextQuickRequest = 1;
const softDeletedRepositoryIds = new Set();
const terminalReplay = (sessionId) => ({
  replay: [
    {
      kind: "output",
      sessionId,
      dataBase64:
        "Rml4dHVyZSB0ZXJtaW5hbDogbm8gcHJvY2VzcyB3YXMgc3RhcnRlZC4NCg==",
      operation: null,
      message: null,
    },
  ],
});
const quickDirectory = (id) => {
  if (id === null) return "/fixture/Quick Requests";
  if (id === repository.id) return repository.repositoryPath;
  throw new Error("Unknown fixture repository");
};
const findQuickRequest = (id) => {
  const record = quickRequests.find((item) => item.task.id === id);
  if (!record) throw new Error("Unknown fixture Quick Request");
  return record;
};

export async function invokeBrowserFixture(name, payload = {}) {
  const request = payload.request || payload;
  let result;
  switch (name) {
    case "app_shell_info":
      result = {
        appName: "OpenCode Project Manager",
        version: "fixture",
        status: "fixture",
        message: "Browser fixture: no Rust connection",
      };
      break;
    case "opencode_models":
      result = [
        {
          providerID: "fixture",
          id: "model",
          name: "Fixture model",
          enabled: true,
          status: null,
        },
      ];
      break;
    case "opencode_model_default":
      result = defaultModel;
      break;
    case "opencode_model_default_set":
      defaultModel = request;
      result = defaultModel;
      break;
    case "opencode_pending_inputs_all":
      result = [];
      break;
    case "quick_request_list":
      result = quickRequests
        .filter(
          ({ task }) =>
            request.history ||
            task.quickRequest.pinned ||
            task.quickRequest.dismissedAt === null,
        )
        .map((record) => ({
          ...record,
          task: {
            ...record.task,
            quickRequest: {
              ...record.task.quickRequest,
              // Fixture requests are treated as recent for the page lifetime.
              pinned:
                record.task.quickRequest.pinned ||
                record.task.quickRequest.dismissedAt === null,
            },
          },
        }));
      break;
    case "quick_request_set_pinned": {
      const record = findQuickRequest(request.requestId);
      record.task.quickRequest.pinned = request.pinned;
      record.task.quickRequest.dismissedAt = request.pinned ? null : timestamp;
      result = null;
      break;
    }
    case "workspace_navigation":
      result = {
        workspaces,
        tasks: quickRequests.map((record) => record.task),
        sessions,
        workspaceRepositories: [
          {
            workspaceId: example.id,
            repositoryId: repository.id,
            checkoutPath: "/fixture/repository",
            checkoutMode: "worktree",
            branch: "fixture",
            verificationStatus: "verified",
            createdAt: timestamp,
          },
        ],
        workspaceSessionContexts: sessions
          .filter((s) => s.owner.owner_type === "workspace")
          .map((s) => ({
            openCodeSessionId: s.openCodeSessionId,
            workspaceId: s.owner.owner_id,
            role: "workspace",
            repositoryId: null,
          })),
        quickRequests,
        workspaceTickets: {
          [example.id]: [
            {
              filename: "example-active.md",
              title: "Example active ticket",
              status: "in_progress",
              hasWorkSession: true,
              projectLabel:
                ticketLabelOverrides.get(`${example.id}:example-active.md`) ??
                example.name,
              modifiedAt: timestamp,
              archived: false,
            },
            {
              filename: "example-blocked.md",
              title: "Example blocked ticket",
              status: "blocked",
              hasWorkSession: false,
              projectLabel:
                ticketLabelOverrides.get(`${example.id}:example-blocked.md`) ??
                example.name,
              modifiedAt: timestamp - 1,
              archived: false,
            },
            {
              filename: "example-draft-session.md",
              title: "Example draft in progress",
              status: "draft",
              hasWorkSession: true,
              projectLabel:
                ticketLabelOverrides.get(
                  `${example.id}:example-draft-session.md`,
                ) ?? example.name,
              modifiedAt: timestamp - 2,
              archived: false,
            },
            {
              filename: "example-new-draft.md",
              title: "Example new draft",
              status: "draft",
              hasWorkSession: false,
              projectLabel:
                ticketLabelOverrides.get(
                  `${example.id}:example-new-draft.md`,
                ) ?? example.name,
              modifiedAt: timestamp - 3,
              archived: false,
            },
          ],
        },
      };
      break;
    case "workspace_tickets_list":
      result = [
        {
          filename: "archived-example.md",
          title:
            "Investigate inability to submit a large Markdown document in the create-ticket prompt",
          status: "done",
          hasWorkSession: false,
          projectLabel: example.name,
          modifiedAt: 1_762_400_000_000,
          archivedAt: "2025-11-14T00:00:00.000Z",
          content:
            '---\ntitle: Investigate inability to submit a large Markdown document in the create-ticket prompt\nstatus: done\narchived_at: "2025-11-14T00:00:00.000Z"\n---\n# Investigate inability to submit a large Markdown document in the create-ticket prompt\n\nThis archived ticket remains readable.',
        },
      ]
        .concat([
          {
            filename: "blocked-example.md",
            title: "Blocked example ticket",
            status: "blocked",
            hasWorkSession: false,
            projectLabel: example.name,
            modifiedAt: 1_793_500_000_000,
            archivedAt: null,
            content:
              "---\ntitle: Blocked example ticket\nstatus: blocked\nowner: Browser fixture\n---\n# Blocked ticket\n\nThis entry verifies blocked-status priority and formatted frontmatter.\n\n- First check\n- Second check",
          },
          {
            filename: "in-progress-example.md",
            title: "In-progress example ticket",
            status: "in_progress",
            hasWorkSession: false,
            projectLabel: example.name,
            modifiedAt: 1_793_600_000_000,
            archivedAt: null,
            content:
              "---\ntitle: In-progress example ticket\nstatus: in_progress\n---\n# In progress\n\nThis entry verifies the in-progress status position.",
          },
          {
            filename: "example.md",
            title: "Example ticket",
            status: "draft",
            hasWorkSession: true,
            projectLabel: example.name,
            modifiedAt: 1_793_700_000_000,
            archivedAt: null,
            content: `---\ntitle: Example ticket\nstatus: draft\nwork_session_id: fixture-session\n---\n# Example ticket\n\nA fixture ticket for the Workspace with readable **Markdown**.\n\n${"This long paragraph checks reader scrolling and keeps the full ticket body available. ".repeat(28)}\n\n## Acceptance checks\n\n- List and reader scroll independently\n- Metadata follows the body\n\n\`\`\`js\nconsole.log("safe fixture Markdown");\n\`\`\``,
          },
          {
            filename: "other-example.md",
            title: "Other-status example",
            status: "review",
            hasWorkSession: false,
            projectLabel: example.name,
            modifiedAt: 1_793_650_000_000,
            archivedAt: null,
            content:
              "---\ntitle: Other-status example\nstatus: review\n---\nAn unknown status follows draft.",
          },
        ])
        .concat(
          createdWorkspaceTickets
            .filter((ticket) => ticket.workspaceId === request.workspaceId)
            .map(({ workspaceId: _workspaceId, ...ticket }) => ticket),
        )
        .map((ticket) => {
          const override = ticketStatusOverrides.get(
            `${request.workspaceId}:${ticket.filename}`,
          );
          if (!override) return ticket;
          return {
            ...ticket,
            status: override.status,
            archivedAt: override.archivedAt,
            content: ticket.content.replace(
              /^status: .*$/m,
              `status: ${override.status}`,
            ),
          };
        })
        .filter(
          (ticket) =>
            (ticket.status === "done" || ticket.status === "cancelled") ===
            Boolean(request.archived),
        );
      break;
    case "workspace_ticket_cancel":
    case "workspace_ticket_uncancel":
      ticketStatusOverrides.set(`${request.workspaceId}:${request.filename}`, {
        status: name === "workspace_ticket_cancel" ? "cancelled" : "draft",
        archivedAt:
          name === "workspace_ticket_cancel" ? new Date().toISOString() : null,
      });
      result = null;
      break;
    case "workspace_ticket_labels": {
      const labels = new Map();
      for (const workspace of workspaces) {
        for (const [key, label] of ticketLabelOverrides) {
          if (!key.startsWith(`${workspace.id}:`) || !label) continue;
          const current = labels.get(label.toLowerCase()) || {
            label,
            ticketCount: 0,
            workspaceCount: new Set(),
          };
          current.ticketCount += 1;
          current.workspaceCount.add(workspace.id);
          labels.set(label.toLowerCase(), current);
        }
        for (const ticket of createdWorkspaceTickets.filter(
          (item) => item.workspaceId === workspace.id,
        )) {
          const label = ticket.projectLabel || workspace.name;
          const key = label.toLowerCase();
          const current = labels.get(key) || {
            label,
            ticketCount: 0,
            workspaceCount: new Set(),
          };
          current.ticketCount += 1;
          current.workspaceCount.add(workspace.id);
          labels.set(key, current);
        }
      }
      labels.set(example.name.toLowerCase(), {
        label: example.name,
        ticketCount: 1,
        workspaceCount: new Set([example.id]),
      });
      result = [...labels.values()].map(
        ({ label, ticketCount, workspaceCount }) => ({
          label,
          ticketCount,
          workspaceCount: workspaceCount.size,
        }),
      );
      break;
    }
    case "workspace_ticket_label_set": {
      const ticket = createdWorkspaceTickets.find(
        (item) =>
          item.workspaceId === request.workspaceId &&
          item.filename === request.filename,
      );
      if (ticket) ticket.projectLabel = request.label;
      else if (
        request.workspaceId === example.id &&
        [
          "example-active.md",
          "example-blocked.md",
          "example-draft-session.md",
          "example-new-draft.md",
        ].includes(request.filename)
      ) {
        const key = `${request.workspaceId}:${request.filename}`;
        ticketLabelOverrides.set(key, request.label);
      }
      result = request.label;
      break;
    }
    case "workspace_ticket_proposal_from_session": {
      if (!request.sessionId) throw new Error("Session was not found");
      if (globalThis.__deferWorkspaceTicketProposal) {
        await new Promise((resolve) => { globalThis.__resolveWorkspaceTicketProposal = resolve; });
      }
      result = {
        workspaceId: null,
        proposal: { title: "Follow up on this session", body: "## Idea\n\nCapture the follow-up from the session." },
      };
      break;
    }
    case "workspace_ticket_proposal_batch": {
      if (!workspaces.some((item) => item.id === request.workspaceId))
        throw new Error("Workspace was not found");
      if (request.requestId) {
        window.dispatchEvent(new CustomEvent("ticket-proposal-progress", {
          detail: { requestId: request.requestId, callId: "fixture-search", tool: "websearch", status: "started" },
        }));
      }
      if (globalThis.__deferWorkspaceTicketProposal) {
        await new Promise((resolve) => { globalThis.__resolveWorkspaceTicketProposal = resolve; });
      }
      if (request.requestId) {
        window.dispatchEvent(new CustomEvent("ticket-proposal-progress", {
          detail: { requestId: request.requestId, callId: "fixture-search", tool: "websearch", status: "completed" },
        }));
      }
      result = {
        status: "success",
        tickets: [
          { title: "Improve workspace onboarding", body: "## Idea\n\nMake first-run setup clearer." },
          ...(request.multiple ? [{ title: "Document workspace setup", body: "## Idea\n\nExplain the setup process." }] : []),
        ],
      };
      break;
    }
    case "workspace_ticket_create_batch": {
      const prior = (request.previouslySaved ?? []).map((entry) => {
        const ticket = createdWorkspaceTickets.find((item) => item.workspaceId === request.workspaceId && item.filename === entry.filename);
        if (!ticket || ticket.content !== entry.content || ticket.hasWorkSession)
          throw new Error("Saved ticket changed before retry.");
        return { ticket, startInvestigation: entry.startInvestigation };
      });
      const saved = [];
      for (const item of request.tickets) {
        const created = await invokeBrowserFixture("workspace_ticket_create", {
          request: { workspaceId: request.workspaceId, title: item.title, body: item.body, startInvestigation: false },
        });
        saved.push({ ticket: created.ticket, startInvestigation: item.startInvestigation });
      }
      const created = [...prior, ...saved].map(({ ticket, startInvestigation }) => {
        const sessionId = startInvestigation ? `ses-fixture-ticket-${++ticketSessionSequence}` : null;
        if (sessionId) {
          ticket.hasWorkSession = true;
          ticket.content = ticket.content.replace("status: draft\n", `status: draft\nwork_session_id: ${sessionId}\n`);
          const stored = createdWorkspaceTickets.find((item) => item.workspaceId === request.workspaceId && item.filename === ticket.filename);
          if (stored) Object.assign(stored, ticket);
        }
        return { ticket, investigationSessionId: sessionId, investigationStarted: Boolean(sessionId), investigationFailureStage: null, investigationFailureMessage: null, investigationSessionBound: sessionId ? true : null };
      });
      result = { created, failedIndex: null, saveError: null, startBlocked: null, incompleteFilename: null };
      break;
    }
    case "workspace_ticket_proposal": {
      if (!workspaces.some((item) => item.id === request.workspaceId))
        throw new Error("Workspace was not found");
      const proposal = {
        title: "Improve workspace onboarding",
        body: "# Improve workspace onboarding\n\n## Idea\n\nMake the first-run setup clearer.",
      };
      if (globalThis.__deferWorkspaceTicketProposal) {
        result = await new Promise((resolve) => {
          globalThis.__resolveWorkspaceTicketProposal = () => resolve(proposal);
        });
      } else result = proposal;
      break;
    }
    case "workspace_ticket_create": {
      const workspace = workspaces.find(
        (item) => item.id === request.workspaceId,
      );
      if (!workspace) throw new Error("Workspace was not found");
      const base =
        request.title
          .toLowerCase()
          .replace(/[^a-z0-9]+/g, "-")
          .replace(/^-|-$/g, "") || "ticket";
      let filename = `${base}.md`;
      let suffix = 2;
      while (
        createdWorkspaceTickets.some(
          (ticket) =>
            ticket.workspaceId === workspace.id && ticket.filename === filename,
        )
      )
        filename = `${base}-${suffix++}.md`;
      const content = `---\ntitle: ${JSON.stringify(request.title)}\nstatus: draft\nproject_label: ${JSON.stringify(workspace.name)}\n---\n\n${request.body}\n`;
      const ticket = {
        filename,
        title: request.title,
        status: "draft",
        hasWorkSession: false,
        opencodeStatus: null,
        projectLabel: workspace.name,
        content,
        modifiedAt: Date.now(),
        archivedAt: null,
      };
      createdWorkspaceTickets.push({ ...ticket, workspaceId: workspace.id });
      result = {
        ticket,
      };
      break;
    }
    case "workspace_ticket_work": {
      const workspace = workspaces.find(
        (item) => item.id === payload.workspaceId,
      );
      if (!workspace) throw new Error("Workspace was not found");
      const key = `${workspace.id}:${payload.filename}`;
      const id =
        workspace.id === example.id && payload.filename === "example.md"
          ? `session-${workspace.id}`
          : `fixture-ticket-work-${workspace.id}-${payload.filename}`;
      const ids = ticketSessions.get(key) || [id];
      ticketSessions.set(key, ids);
      const createdTicket = createdWorkspaceTickets.find(
        (ticket) =>
          ticket.workspaceId === workspace.id &&
          ticket.filename === payload.filename,
      );
      if (createdTicket && !createdTicket.hasWorkSession) {
        createdTicket.hasWorkSession = true;
        createdTicket.content = createdTicket.content.replace(
          "\n---\n",
          `\nwork_session_id: ${ids.at(-1)}\n---\n`,
        );
      }
      const entries = ids.map((sessionId) => {
        let session = sessions.find(
          (item) => item.openCodeSessionId === sessionId,
        );
        if (!session) {
          session = { ...makeSession(workspace), openCodeSessionId: sessionId };
          sessions.push(session);
        }
        return session;
      });
      result = { session: entries.at(-1) };
      break;
    }
    case "workspace_ticket_session_create": {
      const workspace = workspaces.find(
        (item) => item.id === payload.workspaceId,
      );
      if (!workspace) throw new Error("Workspace was not found");
      const key = `${workspace.id}:${payload.filename}`;
      const sessionId = `fixture-ticket-session-${++ticketSessionSequence}`;
      result = { ...makeSession(workspace), openCodeSessionId: sessionId };
      sessions.push(result);
      ticketSessions.set(key, [sessionId]);
      break;
    }
    case "workspace_ticket_session_close": {
      const key = `${payload.workspaceId}:${payload.filename}`;
      const ids = (ticketSessions.get(key) || []).filter(
        (id) => id !== payload.sessionId,
      );
      ticketSessions.set(key, ids);
      result = ids.at(-1) || null;
      break;
    }
    case "repository_catalog":
      result = softDeletedRepositoryIds.has(repository.id) ? [] : [repository];
      break;
    case "repository_directory_page":
      result = {
        directories: [
          {
            path: "/fixture",
            repositories: softDeletedRepositoryIds.has(repository.id)
              ? []
              : [{ repository, enabled: true }],
          },
        ],
      };
      break;
    case "repository_soft_delete_many":
      for (const id of request.repositoryIds) softDeletedRepositoryIds.add(id);
      result = null;
      break;
    case "repository_scan":
      result = { repositories: [repository], errors: [] };
      break;
    case "repository_library_get":
      result = "/fixture/repositories";
      break;
    case "docs_list":
      result = [
        { path: "README.md", repositoryId: null, repositoryName: null },
        {
          path: "guides/getting-started.md",
          repositoryId: null,
          repositoryName: null,
        },
        {
          path: "guides/reference/commands.txt",
          repositoryId: null,
          repositoryName: null,
        },
      ];
      break;
    case "docs_read":
      result = {
        path: payload.request.path,
        contents: "# Fixture\n\nNo files are read.",
      };
      break;
    case "presentation_preferences_get":
      result = {
        shared: { fileNavigator: { width: navigatorWidth } },
        changeReview: {
          mode: changeReviewMode,
          visibleLayers: changeReviewVisibleLayers,
        },
        ports: { selection: portSelection },
        pullRequests: { ...pullRequestFilters },
      };
      break;
    case "pull_request_browser_open": {
      const browserId = nextPrBrowserId++;
      const state = { revision: 2, candidates: prCandidates.map(item => ({ workspaceId: item.workspace.id, workspaceName: item.workspace.name, repositoryId: item.repositoryId, repositoryNameWithOwner: item.repositoryNameWithOwner, hasEligibleTickets: item.tickets.length > 0 })), scope: "recent", selected: null, filters: { ...pullRequestFilters, author: pullRequestFilters.author || null }, authors: [], rows: [], cursor: null, hasMore: false, totalCount: null, searchLimitReached: false, loading: false, stale: false, error: null };
      prBrowsers.set(browserId, state);
      result = { browserId, state: prBrowserSnapshot(state) };
      break;
    }
    case "pull_request_browser_close":
      prBrowsers.delete(payload.browserId);
      prPending.delete(payload.browserId);
      result = null;
      break;
    case "pull_request_browser_transition": {
      const state = prBrowsers.get(request.browserId);
      if (!state) throw new Error("Pull request browser is closed.");
      const action = request.action;
      let pendingToken = null;
      const clear = () => { prPending.delete(request.browserId); state.loading = false; state.rows = []; state.authors = []; state.cursor = null; state.hasMore = false; state.totalCount = null; state.searchLimitReached = false; state.stale = false; state.error = null; };
      if (action.type === "scope") {
        state.revision++; state.scope = action.scope;
        if (state.selected && !prBrowserSnapshot(state).candidates.some(item => item.workspaceId === state.selected.workspaceId && item.repositoryId === state.selected.repositoryId)) { state.selected = null; clear(); }
      } else if (action.type === "select") {
        if (action.candidate && !prBrowserSnapshot(state).candidates.some(item => item.workspaceId === action.candidate.workspaceId && item.repositoryId === action.candidate.repositoryId)) throw new Error("Workspace repository is unavailable.");
        if (JSON.stringify(state.selected) !== JSON.stringify(action.candidate)) { state.revision++; state.selected = action.candidate; clear(); }
      } else if (action.type === "filters") {
        prPending.delete(request.browserId); state.loading = false;
        state.revision++; state.filters = { ...action.filters }; pullRequestFilters = { ...action.filters, author: action.filters.author || "" };
        state.cursor = null; state.hasMore = false; state.totalCount = null; state.searchLimitReached = false; state.stale = state.rows.length > 0; state.error = null;
      } else if (action.type === "failFetch") {
        if (state.loading && prPending.get(request.browserId)?.token === action.pendingToken) {
          prPending.delete(request.browserId); state.loading = false; state.error = "Pull request loading failed. Please try again."; state.revision++;
        }
      } else if ((action.type === "refresh" || action.type === "nextPage") && state.selected && (action.type === "refresh" || (!state.loading && !state.stale && state.hasMore))) {
        const token = nextPrToken++;
        pendingToken = token;
        prPending.set(request.browserId, { token, action: action.type });
        state.loading = true; state.error = null; state.revision++;
        if (action.type === "refresh") { state.cursor = null; state.hasMore = false; state.totalCount = null; state.searchLimitReached = false; state.stale = state.rows.length > 0; }
      }
      result = { state: prBrowserSnapshot(state), pendingToken };
      break;
    }
    case "pull_request_browser_fetch": {
      const state = prBrowsers.get(payload.browserId);
      if (!state) throw new Error("Pull request browser is closed.");
      const pending = prPending.get(payload.browserId);
      if (pending && pending.token === payload.pendingToken) {
        prPending.delete(payload.browserId);
        const candidate = prCandidates.find(item => item.workspace.id === state.selected.workspaceId && item.repositoryId === state.selected.repositoryId);
        const filters = state.filters;
        const rows = fixturePullRequests(candidate).filter(pr => (filters.state === "all" || pr.state.toLowerCase() === filters.state) && (!filters.author || pr.author.login.toLowerCase() === filters.author.toLowerCase()) && (filters.draft === "all" || (filters.draft === "draft") === pr.isDraft));
        const field = ["newest", "oldest"].includes(filters.sort) ? "createdAt" : "updatedAt";
        const direction = ["oldest", "leastRecentlyUpdated"].includes(filters.sort) ? 1 : -1;
        rows.sort((a, b) => direction * a[field].localeCompare(b[field]));
        const offset = pending.action === "nextPage" ? Number(state.cursor) : 0, next = offset + 2;
        const page = rows.slice(offset, next);
        state.rows = pending.action === "nextPage" ? [...state.rows, ...page] : page;
        state.authors = [...new Set([...state.authors, ...page.map(pr => pr.author?.login).filter(Boolean)])].sort();
        state.cursor = next < rows.length ? String(next) : null; state.hasMore = next < rows.length; state.totalCount = rows.length; state.stale = false; state.error = null; state.revision++;
        state.loading = false;
      }
      result = prBrowserSnapshot(state);
      break;
    }
    case "pull_request_review": {
      const candidate = prCandidates.find((item) => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find((item) => item.number === request.number);
      if (!pr || pr.baseRefOid !== request.baseRefOid || pr.headRefOid !== request.headRefOid) throw new Error("Pull request unavailable or changed.");
      result = { repositoryId: candidate.repositoryId, name: candidate.repositoryNameWithOwner, path: "/fixture/repository", comparisonTarget: "main", mergeBase: pr.baseRefOid, comparisonError: null, pathOverrides: [], files: [{ path: "src/example.js", layers: ["sourceCode"], status: "modified", changeSource: "branch", diff: "--- a/src/example.js\n+++ b/src/example.js\n@@ -1 +1 @@\n-hello\n+hello world\n", diffError: null, viewed: false }] };
      break;
    }
    case "pull_request_review_live": {
      const candidate = prCandidates.find((item) => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find((item) => item.number === request.number);
      if (!pr || !request.expectedBase || !request.expectedHead || pr.baseRefOid !== request.expectedBase || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      if (!prManagedCheckouts.has(`${request.repositoryId}:${request.number}:${pr.headRefOid}`)) throw new Error("Pull request checkout has not been provisioned.");
      result = { repositoryId: candidate.repositoryId, name: candidate.repositoryNameWithOwner, path: "/fixture/repository", comparisonTarget: "main", mergeBase: pr.baseRefOid, comparisonError: null, pathOverrides: [], files: [{ path: "src/example.js", layers: ["sourceCode"], status: "modified", changeSource: "workingTree", diff: "--- a/src/example.js\n+++ b/src/example.js\n@@ -1 +1 @@\n-hello\n+hello world\n", diffError: null, viewed: false }] };
      break;
    }
    case "pull_request_latest_head": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      result = pr.headRefOid;
      break;
    }
    case "pull_request_provision": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      prManagedCheckouts.add(`${request.repositoryId}:${request.number}:${pr.headRefOid}`);
      result = `/fixture/pull-request-worktrees/${request.repositoryId}/pr-${request.number}/head-${pr.headRefOid}/checkout`;
      break;
    }
    case "pull_request_possible_definitions": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      if (!prManagedCheckouts.has(`${request.repositoryId}:${request.number}:${pr.headRefOid}`)) throw new Error("Pull request checkout has not been provisioned.");
      result = request.name === "run"
        ? { candidates: [{ path: "src/example.js", line: 1, column: 10, name: "run", label: "Possible definition" }], incomplete: false }
        : { candidates: [], incomplete: false };
      break;
    }
    case "pull_request_source_read": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      if (!prManagedCheckouts.has(`${request.repositoryId}:${request.number}:${pr.headRefOid}`)) throw new Error("Pull request checkout has not been provisioned.");
      if (request.path !== "src/example.js") throw new Error("Could not read pull request source.");
      result = { path: request.path, content: "function run() {\n  return 'fixture source';\n}\n" };
      break;
    }
    case "pull_request_diff_contents": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      if (!prManagedCheckouts.has(`${request.repositoryId}:${request.number}:${pr.headRefOid}`)) throw new Error("Pull request checkout has not been provisioned.");
      if (request.path !== "src/example.js") throw new Error("Could not load pull request file contents.");
      result = { oldContents: "function run() {\n  return 'fixture';\n}\n", newContents: "function run() {\n  return 'fixture source';\n}\n", baseSha: pr.baseRefOid, headSha: pr.headRefOid };
      break;
    }
    case "pull_request_explain_line": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || request.expectedHead !== pr.headRefOid || !prManagedCheckouts.has(`${request.repositoryId}:${request.number}:${pr.headRefOid}`)) throw new Error("Pull request checkout has not been provisioned.");
      if (!request.path || !request.lineNumber || typeof request.selectedLine !== "string" || !request.prompt || !request.model?.providerId || !request.model?.id) throw new Error("Invalid changed-line explanation request.");
      result = { sessionId: `fixture-explanation-${request.number}-${request.lineNumber}`, promptStatus: "submitted" };
      break;
    }
    case "pull_request_tools_list": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      result = [{ repositoryId: candidate.repositoryId, name: candidate.repositoryNameWithOwner, path: "/fixture/repository", packageScripts: ["test"], makeTargets: ["build"], packageScriptEntries: [{ name: "test", directory: "" }], makeTargetEntries: [{ name: "build", directory: "" }], npmInstallNeeded: false }];
      break;
    }
    case "pull_request_tool_terminal_start":
    case "pull_request_workbench_shell_start": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      result = { terminalId: `fixture-pr-terminal-${nextTool++}`, label: name === "pull_request_workbench_shell_start" ? "Fixture shell" : `Fixture ${request.name || request.kind}`, directory: "/fixture/repository" };
      break;
    }
    case "pull_request_os_handoff": {
      const candidate = prCandidates.find(item => item.workspace.id === request.workspaceId && item.repositoryId === request.repositoryId);
      const pr = candidate && fixturePullRequests(candidate).find(item => item.number === request.number);
      if (!pr || !request.expectedHead || pr.headRefOid !== request.expectedHead) throw new Error("Pull request unavailable or changed.");
      result = null;
      break;
    }
    case "presentation_preferences_set_navigator_width":
      navigatorWidth = payload.request.width;
      result = {
        shared: { fileNavigator: { width: navigatorWidth } },
        changeReview: {
          mode: changeReviewMode,
          visibleLayers: changeReviewVisibleLayers,
        },
        ports: { selection: portSelection },
      };
      break;
    case "presentation_preferences_set_change_review_mode":
      if (!["unified", "split"].includes(payload.request.mode))
        throw new Error("Invalid diff mode.");
      changeReviewMode = payload.request.mode;
      result = {
        shared: { fileNavigator: { width: navigatorWidth } },
        changeReview: {
          mode: changeReviewMode,
          visibleLayers: changeReviewVisibleLayers,
        },
        ports: { selection: portSelection },
      };
      break;
    case "presentation_preferences_set_port_selection":
      portSelection = request.selection;
      result = {
        shared: { fileNavigator: { width: navigatorWidth } },
        changeReview: { mode: changeReviewMode },
        ports: { selection: portSelection },
      };
      break;
    case "ports_list":
      result = fixtureListeners;
      break;
    case "ports_stop":
      // Simulate a successful stop in fixture state only; never signal a process.
      fixtureListeners = fixtureListeners.filter(
        (listener) =>
          !(
            listener.pid === payload.pid &&
            listener.identity === payload.identity
          ),
      );
      result = null;
      break;
    case "change_review_rules_get":
      result = changeReviewRules.get(request.workspaceId) || null;
      break;
    case "change_review_rules_accept":
      changeReviewRules.set(request.workspaceId, {
        ...request,
        categories: [],
        baselineRules: [],
        fallbackCategory: "otherChanges",
      });
      result = null;
      break;
    case "change_review_rules_discover":
      result = {
        schemaVersion: 1,
        workspaceRules: [
          {
            categoryId: "generated",
            when: { op: "repo_glob", pattern: "src/generated/**" },
            rationale: "Generated sources follow this repository convention.",
            examples: ["src/generated/api.rs"],
          },
        ],
        preview: [
          {
            categoryId: "generated",
            count: 1,
            examples: ["src/generated/api.rs"],
          },
        ],
      };
      break;
    case "change_review_override_set": {
      const { workspaceId, repositoryId, path, scope, categoryId } = request;
      const key = JSON.stringify([workspaceId, repositoryId]);
      const overrides = changeReviewOverrides.get(key) || [];
      const next = overrides.filter(
        (entry) => !(entry.path === path && entry.scope === scope),
      );
      if (categoryId)
        next.push({ repositoryId, path, scope, categoryId });
      changeReviewOverrides.set(key, next);
      result = next;
      break;
    }
    case "change_review_load": {
      const reviewScope = JSON.stringify([
        payload.request.ownerId,
        payload.request.ticketFilename || "",
        repository.id,
      ]);
      const viewedFiles = viewedReviewFiles.get(reviewScope) || new Set();
      const pathOverrides =
        changeReviewOverrides.get(
          JSON.stringify([payload.request.ownerId, repository.id]),
        ) || [];
      const additionalReviewFiles = Array.from({ length: 23 }, (_, index) => {
        const path = `src/review/file-${String(index + 1).padStart(2, "0")}.js`;
        const previous = `export const value = ${index};`;
        const next = `export const value = ${index + 1};`;
        const exactOverride = pathOverrides.find(
          (entry) => entry.scope === "file" && entry.path === path,
        );
        const folderOverride = pathOverrides
          .filter(
            (entry) =>
              entry.scope === "directory" &&
              path.startsWith(`${entry.path}/`),
          )
          .sort((a, b) => b.path.length - a.path.length)[0];
        return {
          path,
          layers: [exactOverride?.categoryId || folderOverride?.categoryId || "sourceCode"],
          status: "M",
          changeSource: "branch",
          viewed: viewedFiles.has(path),
          diff: `diff --git a/${path} b/${path}\n--- a/${path}\n+++ b/${path}\n@@ -1 +1 @@\n-${previous}\n+${next}\n`,
          diffError: null,
        };
      });
      const layerFixtureFiles = [
        {
          path: "tools/review/native.rs",
          layers: ["sourceCode"],
        },
        {
          path: "tests/review/layers.test.ts",
          layers: ["tests"],
        },
        { path: "package.json", layers: ["dependencies"] },
        { path: "Cargo.lock", layers: ["lockfiles"] },
        { path: "fixtures/sample.json", layers: ["dataFixtures"] },
        {
          path: ".github/workflows/check.yml",
          layers: ["configCi"],
        },
        { path: "docs/review-guide.md", layers: ["docs"] },
        {
          path: "src/generated/api.rs",
          layers: ["generated"],
        },
        { path: "assets/logo.bin", layers: ["otherChanges"] },
      ].map(({ path, layers }, index) => ({
        path,
        layers,
        status: "M",
        changeSource: "workingTree",
        viewed: false,
        diff: `diff --git a/${path} b/${path}\n--- a/${path}\n+++ b/${path}\n@@ -1 +1 @@\n-old fixture ${index}\n+new fixture ${index}\n`,
        diffError: null,
      }));
      result = [
        {
          repositoryId: repository.id,
          name: repository.name,
          path: "/fixture/repository",
          comparisonTarget: "origin/main",
          mergeBase: "fixture-merge-base",
          comparisonError: null,
          pathOverrides,
          files: [
            {
              path: "src/example.js",
              layers: ["sourceCode"],
              status: "M",
              changeSource: "branch",
              viewed: viewedFiles.has("src/example.js"),
              diff: "--- a/src/example.js\n+++ b/src/example.js\n@@ -3,5 +3,5 @@\n function greet(name) {\n-  return 'Hello ' + name;\n+  return `Hello, ${name}!`;\n }\n \n greet('world');\n",
              diffError: null,
            },
            ...additionalReviewFiles,
            ...layerFixtureFiles,
          ],
        },
      ];
      break;
    }
    case "change_review_file_viewed_set": {
      if (
        payload.request.repositoryId !== repository.id ||
        !/^src\/(?:example\.js|review\/file-\d{2}\.js)$/.test(
          payload.request.path,
        )
      )
        throw new Error("Unknown fixture file.");
      const reviewScope = JSON.stringify([
        payload.request.ownerId,
        payload.request.ticketFilename || "",
        payload.request.repositoryId,
      ]);
      const viewedFiles = viewedReviewFiles.get(reviewScope) || new Set();
      if (payload.request.viewed) viewedFiles.add(payload.request.path);
      else viewedFiles.delete(payload.request.path);
      viewedReviewFiles.set(reviewScope, viewedFiles);
      result = {
        headCommit: "fixture-head",
        viewedFiles: [...viewedFiles],
      };
      break;
    }
    case "change_review_full_diff":
      if (
        payload.request.repositoryId !== repository.id ||
        payload.request.path !== "src/example.js"
      )
        throw new Error("Unknown fixture file.");
      result =
        "--- a/src/example.js\n+++ b/src/example.js\n@@ -1,8 +1,8 @@\n // Example fixture\n \n function greet(name) {\n-  return 'Hello ' + name;\n+  return `Hello, ${name}!`;\n }\n \n greet('world');\n // End of file\n";
      break;
    case "new_work_proposal_start":
      result = { sessionId: "fixture-proposal" };
      break;
    case "new_work_proposal_run":
      result = {
        schemaVersion: 1,
        workType: request.workType || "quick_request",
        repositories: [],
        summary:
          request.originalPrompt?.trim().split(/\s+/u).slice(0, 14).join(" ") ||
          "Quick Request",
        suggestedPrompt: `Clarify this Quick Request: ${request.originalPrompt}`,
      };
      break;
    case "new_work_proposal_close":
    case "opencode_session_prompt":
    case "opencode_terminal_resize":
    case "opencode_terminal_write":
    case "opencode_terminal_cleanup":
    case "repo_tool_terminal_resize":
    case "repo_tool_terminal_write":
    case "repo_tool_terminal_cleanup":
      result = null;
      break;
    case "quick_request_resolve_directory":
      result = quickDirectory(request.repositoryId);
      break;
    case "quick_request_create": {
      if (!request.prompt?.trim())
        throw new Error("Enter an original prompt first.");
      const directory =
        request.directory || quickDirectory(request.repositoryId);
      const id = `fixture-quick-${nextQuickRequest++}`;
      const task = {
        id,
        workspaceId: "fixture-quick-requests",
        name: request.summary || `Quick Request ${nextQuickRequest - 1}`,
        slug: id,
        description: null,
        homePath: directory,
        status: "active",
        setupStatus: "ready",
        createdAt: timestamp,
        completedAt: null,
        quickRequest: {
          createdAt: timestamp,
          pinned: false,
          dismissedAt: null,
          expiresAt: null,
          expiredAt: null,
          promotedAt: null,
        },
        setupOperationId: null,
        setupSessionId: null,
        setupCancelledAt: null,
        setupCancellationDetail: null,
      };
      const session = {
        ...makeSession({ id, homePath: directory }),
        owner: { owner_type: "task", owner_id: id },
      };
      const record = { task, session, prompt: request.prompt };
      quickRequests.push(record);
      sessions.push(session);
      result = record;
      break;
    }
    case "quick_request_start_prompt":
      findQuickRequest(request.requestId);
      result = null;
      break;
    case "quick_request_restore":
      result = findQuickRequest(request.requestId);
      break;
    case "quick_request_delete": {
      const record = findQuickRequest(request.requestId);
      quickRequests.splice(quickRequests.indexOf(record), 1);
      sessions.splice(sessions.indexOf(record.session), 1);
      result = null;
      break;
    }
    case "workspace_create": {
      const workspace = makeWorkspace(
        `fixture-created-${nextWorkspace++}`,
        request.name,
      );
      if (request.repositoryId) {
        const selected = [example, ...workspaces].find(
          (entry) => entry.id === request.repositoryId,
        );
        if (selected) workspace.homePath = selected.homePath;
      }
      workspaces.push(workspace);
      result = workspace;
      break;
    }
    case "workspace_rename": {
      const workspace = workspaces.find((item) => item.id === request.workspaceId);
      if (!workspace) throw new Error("Workspace was not found");
      const name = request.name.trim();
      if (!name) throw new Error("Workspace name is required.");
      workspace.name = name;
      result = workspace;
      break;
    }
    case "opencode_session_restore":
      result = sessions.find((s) => s.openCodeSessionId === payload.sessionId);
      if (!result) throw new Error("Unknown fixture session");
      break;
    case "opencode_terminal_replay":
      result = terminalReplay(payload.sessionId);
      break;
    case "opencode_terminal_attach":
      result = terminalReplay(payload.sessionId);
      break;
    case "opencode_session_status":
      result = {
        sessionId: request.sessionId,
        active: null,
        outcome: null,
        applicationStatus: "running",
      };
      break;
    case "opencode_pending_inputs":
      result = { sessionId: request.sessionId, permissions: [], forms: [] };
      break;
    case "opencode_session_reconcile":
      result = {
        sessionId: request.sessionId,
        cursor: null,
        history: {
          sessionId: request.sessionId,
          data: [],
          cursor: { previous: null, next: null },
        },
        active: null,
        permissions: [],
        forms: [],
        durableEvents: [],
        status: "running",
      };
      break;
    case "repo_tools_list":
      result =
        request.ownerId === example.id
          ? [
              {
                repositoryId: repository.id,
                name: repository.name,
                path: "/fixture/repository",
                packageScripts: ["test"],
                makeTargets: ["build"],
                packageScriptEntries: [{ name: "test", directory: "" }],
                makeTargetEntries: [{ name: "build", directory: "" }],
                npmInstallNeeded: false,
              },
            ]
          : [];
      break;
    case "repo_tool_terminal_start":
      result = {
        terminalId: `fixture-tool-${nextTool++}`,
        label: `Fixture ${request.name}`,
        directory: "/fixture/repository",
      };
      break;
    case "repo_tool_terminal_replay":
      result = terminalReplay(payload.terminalId);
      break;
    case "pull_request_tool_terminal_replay":
    case "pull_request_terminal_replay":
      result = terminalReplay(payload.terminalId);
      break;
    default:
      console.error(`[browser fixture] blocked unsupported command: ${name}`);
      throw new Error(
        `Browser fixture does not implement ${name}; no live action was performed.`,
      );
  }
  return structuredClone(result);
}
