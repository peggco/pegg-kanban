(function () {
  "use strict";

  const $ = (id) => document.getElementById(id);

  const els = {
    sidebar: $("sidebar"),
    sidebarBackdrop: $("sidebar-backdrop"),
    panelBackdrop: $("panel-backdrop"),
    board: $("board"),
    boardView: $("board-view"),
    runningView: $("running-view"),
    agentsView: $("agents-view"),
    activityPanel: $("activity-panel"),
    name: $("board-name"),
    repo: $("board-repo"),
    serverState: $("server-state"),
    serverLabel: $("server-label"),
    search: $("search"),
    syncBtn: $("sync-btn"),
    addColumnBtn: $("add-column-btn"),
    newBtn: $("new-btn"),
    menuBtn: $("menu-btn"),
    sidebarClose: $("sidebar-close"),
    manageAgentsBtn: $("manage-agents-btn"),
    providerNotice: $("provider-notice"),
    toasts: $("toasts"),
    projectCard: $("project-card"),
    sideAgents: $("side-agents"),
    sideColumns: $("side-columns"),
    navBoardCount: $("nav-board-count"),
    navRunningCount: $("nav-running-count"),
    navAgentsCount: $("nav-agents-count"),
    railRunningCount: $("rail-running-count"),
    cardModal: $("card-modal"),
    cardForm: $("card-form"),
    cardModalTitle: $("card-modal-title"),
    cardModalEyebrow: $("card-modal-eyebrow"),
    cardColumn: $("card-column"),
    cardIssueFields: $("card-issue-fields"),
    cardDeleteBtn: $("card-delete-btn"),
    cardSubmit: $("card-submit"),
    columnModal: $("column-modal"),
    columnForm: $("column-form"),
    columnModalTitle: $("column-modal-title"),
    columnAgent: $("column-agent"),
    columnOnSuccess: $("column-on-success"),
    columnOrderRow: $("column-order-row"),
    columnMoveLeft: $("column-move-left"),
    columnMoveRight: $("column-move-right"),
    columnDeleteBtn: $("column-delete-btn"),
    columnSubmit: $("column-submit"),
    columnDeleteConfirm: $("column-delete-confirm"),
    columnMoveTo: $("column-move-to"),
    columnDeleteCancel: $("column-delete-cancel"),
    columnDeleteConfirmBtn: $("column-delete-confirm-btn"),
    agentModal: $("agent-modal"),
    agentManagerList: $("agent-manager-list"),
    agentNewBtn: $("agent-new-btn"),
    agentForm: $("agent-form"),
    agentFormTitle: $("agent-form-title"),
    agentBuiltinBadge: $("agent-builtin-badge"),
    agentProviderList: $("agent-provider-list"),
    agentModelList: $("agent-model-list"),
    agentDefaultPrompt: $("agent-default-prompt"),
    agentDeleteBtn: $("agent-delete-btn"),
    agentSubmit: $("agent-submit"),
    syncModal: $("sync-modal"),
    syncForm: $("sync-form"),
    syncProvider: $("sync-provider"),
    syncDetail: $("sync-detail"),
    syncResult: $("sync-result"),
    syncSubmit: $("sync-submit"),
    helpModal: $("help-modal"),
    helpBody: $("help-body"),
  };

  const state = {
    board: null,
    config: null,
    view: "board",
    search: "",
    selectedId: null,
    dragging: null,
    sse: null,
    sseFailures: 0,
    reconnectTimer: null,
    pollTimer: null,
    renderQueued: false,
    sidebarOpen: false,
    popover: null,
    panel: null,
    panelSig: "",
    logBuffers: new Map(),
    rawLogOpen: false,
    rawLogText: null,
    rawLogCardId: null,
    rawLogTimer: null,
    modal: {
      cardEditId: null,
      columnEditId: null,
      agentEditId: null,
    },
  };

  const THEME_KEY = "pegg-kanban-theme";
  const themeQuery = window.matchMedia ? window.matchMedia("(prefers-color-scheme: dark)") : null;
  const mqSidebar = window.matchMedia ? window.matchMedia("(max-width: 1120px)") : null;
  const mqPanel = window.matchMedia ? window.matchMedia("(max-width: 1000px)") : null;
  const reduceMotionQuery = window.matchMedia ? window.matchMedia("(prefers-reduced-motion: reduce)") : null;

  const DEFAULT_AGENT_PROMPT = `You are working on a Kanban card.

Card: {{title}} ({{id}})
Priority: {{priority}}
Labels: {{labels}}
Column: {{column}}

Description:
{{body}}

Repository: {{repo}}
{{environment_block}}
{{issue_block}}
{{comments_block}}

Instructions:
- {{environment_instruction}}
- Implement the task described on the card. If it came from a tracked issue, satisfy the issue.
- Run the relevant tests and fix failures you introduce.
- Commit your changes with a clear conventional-commit message.
- Push the branch to origin if a remote is configured.
- If this card has a tracked issue and the target is a git host, create a change request and reference the issue when appropriate.
- End with a short summary: changes, tests, files, follow-ups.`;

  const SVG_NS = "http://www.w3.org/2000/svg";
  const ICONS = {
    plus: [["path", { d: "M12 5v14M5 12h14" }]],
    more: [
      ["circle", { cx: 5, cy: 12, r: 1.5, fill: "currentColor", stroke: "none" }],
      ["circle", { cx: 12, cy: 12, r: 1.5, fill: "currentColor", stroke: "none" }],
      ["circle", { cx: 19, cy: 12, r: 1.5, fill: "currentColor", stroke: "none" }],
    ],
    check: [["path", { d: "M5 12.5l4.5 4.5L19 7" }]],
    x: [["path", { d: "M6 6l12 12M18 6L6 18" }]],
    play: [["path", { d: "M8 5.5v13l11-6.5z" }]],
    stop: [["rect", { x: 6, y: 6, width: 12, height: 12, rx: 2 }]],
    pencil: [["path", { d: "M4 20h4L19 9l-4-4L4 16z" }], ["path", { d: "M13.5 6.5l4 4" }]],
    trash: [["path", { d: "M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13M10 11v6M14 11v6" }]],
    bot: [
      ["rect", { x: 4, y: 8, width: 16, height: 11, rx: 3 }],
      ["path", { d: "M12 4v4M9 13h.01M15 13h.01M9.5 16.5h5" }],
    ],
    branch: [
      ["circle", { cx: 6, cy: 5, r: 2 }],
      ["circle", { cx: 6, cy: 19, r: 2 }],
      ["circle", { cx: 18, cy: 7, r: 2 }],
      ["path", { d: "M6 7v10M18 9c0 4-4 6-8 6" }],
    ],
    merge: [
      ["circle", { cx: 6, cy: 5, r: 2 }],
      ["circle", { cx: 6, cy: 19, r: 2 }],
      ["circle", { cx: 18, cy: 12, r: 2 }],
      ["path", { d: "M6 7v10M18 12c-4 0-6-2-8-4" }],
    ],
    alert: [["path", { d: "M12 4.5L21 20H3z" }], ["path", { d: "M12 10v4M12 17h.01" }]],
    "arrow-right": [["path", { d: "M4 12h15M13 6l6 6-6 6" }]],
    "arrow-left": [["path", { d: "M20 12H5M11 6l-6 6 6 6" }]],
    refresh: [["path", { d: "M20 11a8 8 0 1 0-2.2 6.3" }], ["path", { d: "M20 5v6h-6" }]],
    repo: [
      ["path", { d: "M5 4h11l3 3v13H5z" }],
      ["path", { d: "M9 4v6h6V4M8 20v-5h8v5" }],
    ],
    message: [["path", { d: "M4 5h16v11H9l-5 4z" }]],
    user: [["circle", { cx: 12, cy: 8, r: 4 }], ["path", { d: "M4 20c1.5-4 5-6 8-6s6.5 2 8 6" }]],
    external: [["path", { d: "M14 4h6v6M20 4l-9 9M18 14v6H4V6h6" }]],
    dot: [["circle", { cx: 12, cy: 12, r: 3, fill: "currentColor", stroke: "none" }]],
  };

  function svgIcon(name) {
    const def = ICONS[name] || ICONS.dot;
    const svg = document.createElementNS(SVG_NS, "svg");
    svg.setAttribute("viewBox", "0 0 24 24");
    svg.setAttribute("fill", "none");
    svg.setAttribute("stroke", "currentColor");
    svg.setAttribute("stroke-width", "1.8");
    svg.setAttribute("stroke-linecap", "round");
    svg.setAttribute("stroke-linejoin", "round");
    svg.setAttribute("aria-hidden", "true");
    svg.setAttribute("class", "ic");
    def.forEach(function (spec) {
      const node = document.createElementNS(SVG_NS, spec[0]);
      const attrs = spec[1] || {};
      Object.keys(attrs).forEach(function (key) { node.setAttribute(key, attrs[key]); });
      svg.appendChild(node);
    });
    return svg;
  }

  function el(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined && text !== null) node.textContent = String(text);
    return node;
  }

  function clear(node) {
    while (node.firstChild) node.removeChild(node.firstChild);
    return node;
  }

  function formField(form, name) {
    return form.querySelector('[name="' + name + '"]');
  }

  function fieldValue(form, name) {
    const field = formField(form, name);
    return field ? String(field.value || "") : "";
  }

  function setFieldValue(form, name, value) {
    const field = formField(form, name);
    if (field) field.value = value === undefined || value === null ? "" : String(value);
  }

  function splitLabels(value) {
    return String(value || "")
      .split(",")
      .map(function (part) { return part.trim(); })
      .filter(Boolean);
  }

  function reducedMotion() {
    return !!(reduceMotionQuery && reduceMotionQuery.matches);
  }

  function matchesMedia(mq) {
    return !!(mq && mq.matches);
  }

  function initials(name) {
    const clean = String(name || "").trim();
    if (!clean) return "?";
    const parts = clean.split(/[\s._/-]+/).filter(Boolean);
    if (!parts.length) return clean.slice(0, 2).toUpperCase();
    if (parts.length === 1) return parts[0].slice(0, 2).toUpperCase();
    return (parts[0].charAt(0) + parts[1].charAt(0)).toUpperCase();
  }

  function avatarEl(name, extra) {
    const node = el("span", "avatar" + (extra ? " " + extra : ""), initials(name));
    node.setAttribute("aria-hidden", "true");
    return node;
  }

  function parseTime(value) {
    if (!value) return null;
    const t = Date.parse(value);
    return isNaN(t) ? null : t;
  }

  function relativeTime(value) {
    const t = parseTime(value);
    if (t == null) return "";
    const diff = Date.now() - t;
    if (diff < 45000) return "just now";
    const mins = Math.round(diff / 60000);
    if (mins < 60) return mins + "m ago";
    const hours = Math.round(mins / 60);
    if (hours < 24) return hours + "h ago";
    const days = Math.round(hours / 24);
    if (days < 7) return days + "d ago";
    try {
      return new Date(t).toLocaleDateString(undefined, { month: "short", day: "numeric" });
    } catch (err) {
      return new Date(t).toISOString().slice(0, 10);
    }
  }

  function absoluteTime(value) {
    const t = parseTime(value);
    if (t == null) return "";
    try {
      return new Date(t).toLocaleString();
    } catch (err) {
      return new Date(t).toISOString();
    }
  }

  function baseName(value) {
    const s = String(value || "").replace(/[\\/]+$/, "");
    const bits = s.split(/[\\/]/);
    return bits[bits.length - 1] || s;
  }

  function shortCardId(id) {
    const value = String(id || "");
    const parts = value.split("-");
    return "#" + (parts[parts.length - 1] || value).slice(0, 4);
  }


  function storedTheme() {
    try {
      const value = localStorage.getItem(THEME_KEY);
      return value === "light" || value === "dark" ? value : null;
    } catch (err) {
      return null;
    }
  }

  function preferredTheme() {
    return themeQuery && themeQuery.matches ? "dark" : "light";
  }

  function applyTheme(theme) {
    const next = theme === "dark" ? "dark" : "light";
    document.documentElement.setAttribute("data-theme", next);
    document.documentElement.classList.toggle("dark", next === "dark");
    const meta = document.querySelector('meta[name="theme-color"]');
    if (meta) meta.setAttribute("content", next === "dark" ? "#070707" : "#ffffff");
    const label = next === "dark" ? "Switch to light theme" : "Switch to dark theme";
    document.querySelectorAll("[data-theme-btn]").forEach(function (btn) {
      btn.setAttribute("aria-label", label);
      btn.setAttribute("title", label);
      btn.setAttribute("aria-pressed", next === "dark" ? "true" : "false");
    });
  }

  function toggleTheme() {
    const next = document.documentElement.getAttribute("data-theme") === "dark" ? "light" : "dark";
    applyTheme(next);
    try {
      localStorage.setItem(THEME_KEY, next);
    } catch (err) {
    }
  }

  applyTheme(storedTheme() || preferredTheme());
  if (themeQuery) {
    const onSchemeChange = function (event) {
      if (!storedTheme()) applyTheme(event.matches ? "dark" : "light");
    };
    if (themeQuery.addEventListener) themeQuery.addEventListener("change", onSchemeChange);
    else if (themeQuery.addListener) themeQuery.addListener(onSchemeChange);
  }


  const query = new URLSearchParams(window.location.search);
  if (query.get("token")) {
    try {
      sessionStorage.setItem("pegg-kanban-token", query.get("token"));
    } catch (err) {
    }
  }

  function token() {
    try {
      return sessionStorage.getItem("pegg-kanban-token") || "";
    } catch (err) {
      return "";
    }
  }

  async function api(path, options) {
    const opts = Object.assign({}, options || {});
    const headers = Object.assign({}, opts.headers || {});
    if (opts.body !== undefined && typeof opts.body !== "string") {
      opts.body = JSON.stringify(opts.body);
    }
    if (opts.body !== undefined) {
      headers["Content-Type"] = "application/json";
    }
    const auth = token();
    if (auth) headers["X-PegG-Token"] = auth;
    opts.headers = headers;
    const res = await fetch(path, opts);
    const text = await res.text();
    const contentType = res.headers.get("content-type") || "";
    if (!res.ok) {
      let message = text;
      try {
        const parsed = JSON.parse(text);
        if (parsed && parsed.error) message = parsed.error;
      } catch (err) {
      }
      throw new Error(message || res.statusText);
    }
    if (contentType.indexOf("application/json") >= 0) {
      return text ? JSON.parse(text) : null;
    }
    return text;
  }

  function toast(message, kind) {
    const node = el("div", "toast" + (kind ? " " + kind : ""), message);
    els.toasts.appendChild(node);
    window.setTimeout(function () { node.remove(); }, 4200);
  }

  function setServer(ok, label) {
    els.serverState.classList.toggle("ok", !!ok);
    els.serverState.classList.toggle("bad", !ok);
    els.serverLabel.textContent = label || (ok ? "connected" : "offline");
  }


  function columns() {
    return state.board && Array.isArray(state.board.columns) ? state.board.columns : [];
  }

  function cards() {
    return state.board && Array.isArray(state.board.cards) ? state.board.cards : [];
  }

  function agents() {
    return state.board && Array.isArray(state.board.agents) ? state.board.agents : [];
  }

  function findColumn(id) {
    const list = columns();
    for (let i = 0; i < list.length; i += 1) {
      if (list[i].id === id) return list[i];
    }
    return null;
  }

  function columnName(id) {
    if (!id) return "";
    const col = findColumn(id);
    return col ? col.name : id;
  }

  function findAgent(id) {
    if (!id) return null;
    const list = agents();
    for (let i = 0; i < list.length; i += 1) {
      if (list[i].id === id) return list[i];
    }
    return null;
  }

  function findCard(id) {
    if (!id) return null;
    const list = cards();
    for (let i = 0; i < list.length; i += 1) {
      if (list[i].id === id) return list[i];
    }
    return null;
  }

  function columnAgent(column) {
    return column ? findAgent(column.agent_id) : null;
  }

  function sortedCards(columnID) {
    return cards()
      .filter(function (card) { return card.column === columnID; })
      .sort(function (a, b) {
        if (a.position !== b.position) return a.position - b.position;
        return String(a.created_at).localeCompare(String(b.created_at));
      });
  }

  function matchesSearch(card) {
    if (!state.search) return true;
    const haystack = [
      card.id,
      card.title,
      card.body,
      card.assignee,
      card.source,
      (card.labels || []).join(" "),
      cardKeyLabel(card),
      card.issue && card.issue.repo,
    ]
      .join(" ")
      .toLowerCase();
    return haystack.indexOf(state.search) >= 0;
  }

  function isCardActive(card) {
    const run = card.run || {};
    const merge = card.merge || {};
    return run.status === "running" || run.status === "queued" || merge.status === "running";
  }

  function hasFinishedRun(card) {
    const run = card.run || {};
    const merge = card.merge || {};
    return ["succeeded", "failed", "cancelled"].indexOf(run.status) >= 0 ||
      ["succeeded", "failed"].indexOf(merge.status) >= 0;
  }

  function cardKeyLabel(card) {
    const issue = card.issue;
    if (issue) {
      let label = issue.key || "";
      if (!label && issue.number) {
        label = (issue.repo ? issue.repo + "#" : "#") + issue.number;
      }
      if (!label) label = "issue";
      if (issue.provider) label = issue.provider + " " + label;
      return label;
    }
    if (card.source && card.source !== "manual") return card.source;
    return "";
  }

  function agentSub(agent) {
    const parts = [agent.provider, agent.model].filter(Boolean);
    return parts.length ? parts.join(" / ") : "default provider";
  }

  function activeAgentName(card) {
    const acts = Array.isArray(card.activity) ? card.activity : [];
    for (let i = acts.length - 1; i >= 0; i -= 1) {
      const a = acts[i];
      if (a && a.kind === "run" && a.agent_name) return a.agent_name;
    }
    const col = findColumn(card.column);
    const agent = columnAgent(col);
    if (agent) return agent.name;
    if (card.assignee) return card.assignee;
    return "Agent";
  }

  function colFlagClass(column) {
    if (!column) return "";
    if (column.merge) return "merge";
    if (column.worktree) return "worktree";
    if (column.trigger) return "trigger";
    if (column.terminal) return "terminal";
    return "";
  }

  function columnSummary(column) {
    const parts = [column.name];
    const agent = columnAgent(column);
    if (agent) parts.push(agent.name);
    if (column.trigger) parts.push("auto-run");
    if (column.worktree) parts.push("worktree");
    if (column.merge) parts.push("auto-merge");
    if (column.on_success) parts.push("next: " + columnName(column.on_success));
    if (column.wip) parts.push("WIP " + column.wip);
    if (column.terminal) parts.push("terminal");
    return parts.join(" · ");
  }

  function statusInfo(card) {
    const run = card.run || {};
    const merge = card.merge || {};
    const name = activeAgentName(card);
    if (run.status === "running") return { cls: "running", text: name + " is working" };
    if (run.status === "queued") return { cls: "queued", text: name + " is queued" };
    if (merge.status === "running") return { cls: "running", text: "Merging branch…" };
    if (merge.status === "failed") return { cls: "failed", text: "Merge failed" };
    if (run.status === "failed") return { cls: "failed", text: name + " failed" };
    if (run.status === "cancelled") return { cls: "cancelled", text: "Run cancelled" };
    if (merge.status === "succeeded") return { cls: "success", text: "Merged" };
    if (run.status === "succeeded") return { cls: "success", text: "Run succeeded" };
    return { cls: "idle", text: "Idle" };
  }

  function cardStatusInfo(card) {
    const run = card.run || {};
    const merge = card.merge || {};
    if (run.status === "running") return { cls: "running", text: "working" };
    if (run.status === "queued") return { cls: "queued", text: "queued" };
    if (merge.status === "running") return { cls: "running", text: "merging" };
    if (merge.status === "failed") return { cls: "failed", text: "merge failed" };
    if (run.status === "failed") return { cls: "failed", text: "failed" };
    if (run.status === "cancelled") return { cls: "cancelled", text: "cancelled" };
    if (merge.status === "succeeded") return { cls: "success", text: "merged" };
    if (run.status === "succeeded") return { cls: "success", text: "done" };
    return null;
  }

  function statusPillEl(info) {
    const pill = el("span", "status-pill " + (info.cls || "idle"));
    pill.appendChild(el("span", "sdot"));
    pill.appendChild(document.createTextNode(info.text || ""));
    return pill;
  }


  function appendInline(target, text) {
    const re = /(`[^`\n]+`|\*\*[^*\n]+\*\*)/g;
    let last = 0;
    let match;
    while ((match = re.exec(text))) {
      if (match.index > last) target.appendChild(document.createTextNode(text.slice(last, match.index)));
      const token = match[0];
      if (token.charAt(0) === "`") {
        target.appendChild(el("code", null, token.slice(1, -1)));
      } else {
        target.appendChild(el("strong", null, token.slice(2, -2)));
      }
      last = re.lastIndex;
    }
    if (last < text.length) target.appendChild(document.createTextNode(text.slice(last)));
  }

  function appendTextBlocks(target, chunk) {
    const lines = String(chunk).split("\n");
    let para = [];
    let list = null;

    function flushPara() {
      if (!para.length) return;
      const p = el("div", "md-p");
      appendInline(p, para.join("\n"));
      target.appendChild(p);
      para = [];
    }

    function flushList() {
      if (list) {
        target.appendChild(list.el);
        list = null;
      }
    }

    for (let i = 0; i < lines.length; i += 1) {
      const line = lines[i];
      const trimmed = line.trim();
      if (!trimmed) {
        flushPara();
        flushList();
        continue;
      }
      const heading = /^#{1,4}\s+(.*)$/.exec(trimmed);
      if (heading) {
        flushPara();
        flushList();
        const h = el("div", "md-heading");
        appendInline(h, heading[1]);
        target.appendChild(h);
        continue;
      }
      const ul = /^\s*[-*]\s+(.*)$/.exec(line);
      const ol = /^\s*\d+[.)]\s+(.*)$/.exec(line);
      if (ul || ol) {
        flushPara();
        const tag = ul ? "ul" : "ol";
        if (!list || list.tag !== tag) {
          flushList();
          list = { tag: tag, el: el(tag) };
        }
        const li = el("li");
        appendInline(li, ul ? ul[1] : ol[1]);
        list.el.appendChild(li);
        continue;
      }
      flushList();
      para.push(line);
    }
    flushPara();
    flushList();
  }

  function renderRichText(target, text) {
    const source = String(text == null ? "" : text).replace(/\r\n?/g, "\n");
    const fence = /```([^\n`]*)\n?([\s\S]*?)```/g;
    let last = 0;
    let match;
    while ((match = fence.exec(source))) {
      if (match.index > last) appendTextBlocks(target, source.slice(last, match.index));
      const lang = match[1].trim();
      const codeText = match[2].replace(/\n$/, "");
      const wrap = el("div", "code-block");
      if (lang) wrap.appendChild(el("span", "code-lang", lang));
      wrap.appendChild(el("pre", null, codeText));
      target.appendChild(wrap);
      last = fence.lastIndex;
    }
    if (last < source.length) appendTextBlocks(target, source.slice(last));
    if (!target.childNodes.length && source.trim()) appendInline(target, source);
  }


  function closePopover() {
    if (!state.popover) return;
    if (state.popover.el._cleanup) state.popover.el._cleanup();
    state.popover.el.remove();
    state.popover = null;
  }

  function openPopover(anchor, build) {
    closePopover();
    const pop = el("div", "popover");
    pop.setAttribute("role", "menu");
    build(pop);
    document.body.appendChild(pop);
    const rect = anchor.getBoundingClientRect();
    const pw = pop.offsetWidth;
    const ph = pop.offsetHeight;
    const left = Math.min(Math.max(8, rect.left), Math.max(8, window.innerWidth - pw - 8));
    let top = rect.bottom + 6;
    if (top + ph > window.innerHeight - 8) top = Math.max(8, rect.top - ph - 6);
    pop.style.left = left + "px";
    pop.style.top = top + "px";
    state.popover = { el: pop, anchor: anchor };

    const onPointer = function (event) {
      if (!state.popover) return;
      if (state.popover.el.contains(event.target) || state.popover.anchor.contains(event.target)) return;
      closePopover();
    };
    const onKey = function (event) {
      if (event.key === "Escape") {
        event.stopPropagation();
        closePopover();
      }
    };
    const onDismiss = function () { closePopover(); };
    const onScroll = function (event) {
      if (state.popover && state.popover.el.contains(event.target)) return;
      closePopover();
    };
    pop._cleanup = function () {
      document.removeEventListener("pointerdown", onPointer, true);
      document.removeEventListener("keydown", onKey, true);
      window.removeEventListener("resize", onDismiss);
      window.removeEventListener("scroll", onScroll, true);
    };
    document.addEventListener("pointerdown", onPointer, true);
    document.addEventListener("keydown", onKey, true);
    window.addEventListener("resize", onDismiss);
    window.addEventListener("scroll", onScroll, true);
    const first = pop.querySelector("button:not(:disabled)");
    if (first) first.focus();
  }

  function popoverItem(opts) {
    const btn = el("button", "popover-item" + (opts.danger ? " danger" : ""));
    btn.type = "button";
    btn.setAttribute("role", "menuitem");
    if (opts.disabled) btn.disabled = true;
    if (opts.checked !== undefined) {
      const check = el("span", "popover-check");
      if (opts.checked) check.appendChild(svgIcon("check"));
      btn.appendChild(check);
    }
    if (opts.avatar) btn.appendChild(avatarEl(opts.avatar, "sm"));
    if (opts.icon) btn.appendChild(svgIcon(opts.icon));
    const labels = el("span", "popover-label");
    labels.appendChild(el("span", "popover-name", opts.label));
    if (opts.hint) labels.appendChild(el("span", "popover-hint", opts.hint));
    btn.appendChild(labels);
    if (opts.onClick) {
      btn.addEventListener("click", function (event) {
        event.preventDefault();
        opts.onClick();
      });
    }
    return btn;
  }


  function syncResponsiveChrome() {
    const panelOverlay = matchesMedia(mqPanel);
    const sidebarOverlay = matchesMedia(mqSidebar);
    if (els.panelBackdrop) {
      els.panelBackdrop.hidden = !(state.selectedId && panelOverlay);
    }
    if (els.sidebarBackdrop) {
      els.sidebarBackdrop.hidden = !(state.sidebarOpen && sidebarOverlay);
    }
  }

  function openSidebar() {
    state.sidebarOpen = true;
    els.sidebar.classList.add("open");
    syncResponsiveChrome();
  }

  function closeSidebar() {
    state.sidebarOpen = false;
    els.sidebar.classList.remove("open");
    syncResponsiveChrome();
  }

  function toggleSidebar() {
    if (state.sidebarOpen) closeSidebar();
    else openSidebar();
  }

  function closeSidebarIfOverlay() {
    if (matchesMedia(mqSidebar)) closeSidebar();
  }

  function setView(view) {
    if (view !== "board" && view !== "running" && view !== "agents") return;
    state.view = view;
    closeSidebarIfOverlay();
    render();
  }


  function allModals() {
    return [els.cardModal, els.columnModal, els.agentModal, els.syncModal, els.helpModal];
  }

  function isModalOpen() {
    return allModals().some(function (modal) { return modal && !modal.hidden; });
  }

  function openModal(modalEl, focusSelector) {
    closePopover();
    modalEl.hidden = false;
    window.setTimeout(function () {
      if (modalEl.hidden) return;
      const target = focusSelector ? modalEl.querySelector(focusSelector) : null;
      if (target) target.focus();
    }, 30);
  }

  function closeModal(modalEl) {
    if (!modalEl) return;
    modalEl.hidden = true;
    if (modalEl === els.cardModal) state.modal.cardEditId = null;
    if (modalEl === els.columnModal) {
      state.modal.columnEditId = null;
      els.columnDeleteConfirm.hidden = true;
    }
    if (modalEl === els.agentModal) state.modal.agentEditId = null;
  }

  function closeTopmostModal() {
    const order = [els.agentModal, els.columnModal, els.cardModal, els.syncModal, els.helpModal];
    for (let i = 0; i < order.length; i += 1) {
      if (order[i] && !order[i].hidden) {
        closeModal(order[i]);
        return true;
      }
    }
    return false;
  }


  async function loadBoard() {
    try {
      state.board = await api("/api/board");
      if (!state.board || !Array.isArray(state.board.columns)) state.board = null;
      if (state.board) {
        pruneLogBuffers(state.board);
        if (state.selectedId && !findCard(state.selectedId)) {
          closePanel();
        }
        render();
      }
      setServer(true, "connected");
    } catch (err) {
      setServer(false, "offline");
      toast("Cannot load board: " + err.message, "error");
    }
  }

  async function loadConfig() {
    try {
      state.config = await api("/api/config");
    } catch (err) {
      state.config = null;
    }
    applyProviderAvailability();
  }

  function providers() {
    const list = state.config && Array.isArray(state.config.providers) ? state.config.providers : [];
    return list.filter(function (info) { return info && info.id; });
  }

  function providerInfo(provider) {
    const list = providers();
    for (let i = 0; i < list.length; i += 1) {
      if (list[i].id === provider) return list[i];
    }
    return null;
  }

  function providerLabel(provider) {
    const info = providerInfo(provider);
    if (info && info.label) return info.label;
    return provider;
  }

  function applyProviderAvailability() {
    let anyAvailable = false;
    let known = 0;
    providers().forEach(function (info) {
      known += 1;
      if (info.available === false) {
        if (els.providerNotice) {
          els.providerNotice.textContent = info.detail || info.label + " sync is unavailable. Manual cards and agent runs still work.";
          els.providerNotice.hidden = false;
        }
      } else {
        anyAvailable = true;
      }
    });
    if (els.providerNotice && (anyAvailable || known === 0)) {
      els.providerNotice.hidden = true;
      els.providerNotice.textContent = "";
    }
    els.syncBtn.disabled = known > 0 && !anyAvailable;
    els.syncBtn.title = els.syncBtn.disabled
      ? "No issue provider is available"
      : "Sync integration issues";
  }


  function scheduleRender() {
    if (state.renderQueued || state.dragging) return;
    state.renderQueued = true;
    window.requestAnimationFrame(function () {
      state.renderQueued = false;
      if (state.dragging) return;
      render();
    });
  }

  function render() {
    if (!state.board) return;
    renderTopbar();
    renderSidebar();
    els.boardView.hidden = state.view !== "board";
    els.runningView.hidden = state.view !== "running";
    els.agentsView.hidden = state.view !== "agents";
    if (state.view === "board") renderBoard();
    else if (state.view === "running") renderRunningView();
    else renderAgentsView();
    renderActivityPanel();
    syncResponsiveChrome();
  }

  function renderTopbar() {
    const board = state.board;
    const displayName = board.name || board.repo || "Pegg Kanban";
    els.name.textContent = displayName;
    els.name.title = displayName;
    document.title = displayName && displayName !== "Kanban" && displayName !== "Pegg Kanban"
      ? displayName + " · Pegg Kanban"
      : "Pegg Kanban";
    const repo = board.repo || (state.config && state.config.workdir) || "";
    els.repo.textContent = repo;
    els.repo.title = repo;
  }

  function renderSidebar() {
    const cols = columns();
    const allCards = cards();
    const allAgents = agents();
    const runningCount = allCards.filter(isCardActive).length;

    els.navBoardCount.textContent = String(cols.length);
    els.navRunningCount.textContent = runningCount ? String(runningCount) : "";
    els.navRunningCount.classList.toggle("alert", runningCount > 0);
    els.navAgentsCount.textContent = String(allAgents.length);
    els.railRunningCount.hidden = runningCount === 0;
    els.railRunningCount.textContent = String(runningCount);

    document.querySelectorAll("[data-view]").forEach(function (btn) {
      const active = btn.getAttribute("data-view") === state.view;
      if (btn.classList.contains("side-nav-item")) {
        btn.classList.toggle("active", active);
        if (active) btn.setAttribute("aria-current", "page");
        else btn.removeAttribute("aria-current");
      }
      if (btn.hasAttribute("data-rail")) {
        btn.classList.toggle("active", active);
        btn.setAttribute("aria-pressed", active ? "true" : "false");
      }
    });

    renderProjectCard();
    renderSideAgents();
    renderSideColumns();
  }

  function renderProjectCard() {
    const root = clear(els.projectCard);
    const board = state.board;
    const repoRaw = board.repo || (state.config && state.config.workdir) || board.name || "workspace";
    const repoDisplay = board.repo || (state.config && state.config.workdir ? baseName(state.config.workdir) : repoRaw);
    const branch = (state.config && state.config.base_branch) || "main";

    const top = el("div", "pc-top");
    const iconBox = el("span", "pc-icon");
    iconBox.appendChild(svgIcon("repo"));
    const titles = el("div", "pc-titles");
    const repoNode = el("div", "pc-repo", repoDisplay);
    repoNode.title = repoRaw;
    const branchNode = el("div", "pc-branch");
    branchNode.appendChild(svgIcon("branch"));
    branchNode.appendChild(el("span", null, branch));
    branchNode.title = "Base branch: " + branch;
    titles.appendChild(repoNode);
    titles.appendChild(branchNode);
    top.appendChild(iconBox);
    top.appendChild(titles);
    root.appendChild(top);

    const flow = el("div", "pc-workflow");
    const worktreeCols = columns().filter(function (c) { return c.worktree; });
    const mergeCols = columns().filter(function (c) { return c.merge; });
    const triggerCols = columns().filter(function (c) { return c.trigger; });

    function flowRow(label, cols) {
      const row = el("div", "pc-flow-row");
      row.appendChild(el("span", "label", label));
      const value = el("span", "value" + (cols.length ? " on" : ""), cols.length
        ? cols.map(function (c) { return c.name; }).join(", ")
        : "Not set");
      value.title = value.textContent;
      row.appendChild(value);
      return row;
    }

    flow.appendChild(flowRow("Worktree opens in", worktreeCols));
    flow.appendChild(flowRow("Auto-merges in", mergeCols));
    if (triggerCols.length) flow.appendChild(flowRow("Agents run in", triggerCols));
    root.appendChild(flow);
  }

  function renderSideAgents() {
    const root = clear(els.sideAgents);
    const list = agents();
    if (!list.length) {
      root.appendChild(el("div", "side-empty", "No agents yet"));
      return;
    }
    list.forEach(function (agent) {
      const row = el("div", "side-agent");
      const main = el("button", "side-agent-main");
      main.type = "button";
      main.title = agent.description || agent.name;
      main.appendChild(avatarEl(agent.name, "sm"));
      const textWrap = el("span", "side-agent-text");
      textWrap.appendChild(el("span", "side-agent-name", agent.name));
      textWrap.appendChild(el("span", "side-agent-sub", agentSub(agent)));
      main.appendChild(textWrap);
      main.addEventListener("click", function () { openAgentModal(agent.id); });

      const edit = el("button", "side-agent-edit");
      edit.type = "button";
      edit.setAttribute("aria-label", "Edit agent " + agent.name);
      edit.title = "Edit agent";
      edit.appendChild(svgIcon("pencil"));
      edit.addEventListener("click", function (event) {
        event.stopPropagation();
        openAgentModal(agent.id);
      });
      row.appendChild(main);
      row.appendChild(edit);
      root.appendChild(row);
    });
  }

  function renderSideColumns() {
    const root = clear(els.sideColumns);
    const cols = columns();
    if (!cols.length) {
      root.appendChild(el("div", "side-empty", "No columns"));
      return;
    }
    cols.forEach(function (column) {
      const total = sortedCards(column.id).length;
      const btn = el("button", "side-col");
      btn.type = "button";
      btn.appendChild(el("span", "side-col-dot " + colFlagClass(column)));
      btn.appendChild(el("span", "side-col-name", column.name));
      const over = column.wip && total > column.wip;
      btn.appendChild(el("span", "side-col-count" + (over ? " over" : ""), column.wip ? total + "/" + column.wip : String(total)));
      btn.title = columnSummary(column) + " · " + total + " card" + (total === 1 ? "" : "s");
      btn.addEventListener("click", function () {
        closeSidebarIfOverlay();
        scrollToColumn(column.id);
      });
      root.appendChild(btn);
    });
  }

  function scrollToColumn(id) {
    if (!state.board) return;
    if (state.view !== "board") {
      state.view = "board";
      render();
    }
    let target = null;
    els.board.querySelectorAll(".column").forEach(function (node) {
      if (node.dataset.column === id) target = node;
    });
    if (!target) return;
    const boardRect = els.board.getBoundingClientRect();
    const targetRect = target.getBoundingClientRect();
    const left = Math.max(0, els.board.scrollLeft + (targetRect.left - boardRect.left) - 16);
    if (typeof els.board.scrollTo === "function") {
      try {
        els.board.scrollTo({ left: left, behavior: reducedMotion() ? "auto" : "smooth" });
      } catch (err) {
        els.board.scrollLeft = left;
      }
    } else {
      els.board.scrollLeft = left;
    }
    target.classList.add("flash");
    window.setTimeout(function () { target.classList.remove("flash"); }, 950);
  }


  function clearDropIndicators(root) {
    root.querySelectorAll(".drop-before, .drop-after").forEach(function (node) {
      node.classList.remove("drop-before", "drop-after");
    });
  }

  function updateDropIndicator(event, list) {
    clearDropIndicators(list);
    const items = Array.prototype.slice.call(list.querySelectorAll(".card:not(.dragging)"));
    for (let i = 0; i < items.length; i += 1) {
      const rect = items[i].getBoundingClientRect();
      if (event.clientY < rect.top + rect.height / 2) {
        items[i].classList.add("drop-before");
        return;
      }
    }
    if (items.length) items[items.length - 1].classList.add("drop-after");
  }

  function renderBoard() {
    const scrollLeft = els.board.scrollLeft;
    const colScrolls = {};
    els.board.querySelectorAll(".column").forEach(function (col) {
      const list = col.querySelector(".cards");
      if (list) colScrolls[col.dataset.column] = list.scrollTop;
    });

    const fragment = document.createDocumentFragment();
    const cols = columns();

    cols.forEach(function (column) {
      const all = sortedCards(column.id);
      const visible = all.filter(matchesSearch);
      const total = all.length;
      const section = el("section", "column");
      section.dataset.column = column.id;
      section.setAttribute("aria-label", column.name);

      const head = el("div", "column-head");
      const row = el("div", "col-head-row");
      const dot = el("span", "col-dot " + colFlagClass(column));
      dot.title = columnSummary(column);
      const title = el("h2", null, column.name);
      title.title = columnSummary(column);
      const over = column.wip && total > column.wip;
      const count = el("span", "count" + (over ? " over" : ""), column.wip ? total + "/" + column.wip : String(total));
      count.title = column.wip ? total + " of " + column.wip + " WIP" : total + " card" + (total === 1 ? "" : "s");

      const actions = el("div", "col-actions");
      const addBtn = el("button", "icon-btn");
      addBtn.type = "button";
      addBtn.title = "Add card to " + column.name;
      addBtn.setAttribute("aria-label", "Add card to " + column.name);
      addBtn.appendChild(svgIcon("plus"));
      addBtn.addEventListener("click", function (event) {
        event.stopPropagation();
        openCardModal(null, column.id);
      });
      const menuBtn = el("button", "icon-btn");
      menuBtn.type = "button";
      menuBtn.title = "Column options";
      menuBtn.setAttribute("aria-label", "Column options for " + column.name);
      menuBtn.appendChild(svgIcon("more"));
      menuBtn.addEventListener("click", function (event) {
        event.stopPropagation();
        openColumnMenu(menuBtn, column);
      });
      actions.appendChild(addBtn);
      actions.appendChild(menuBtn);
      row.appendChild(dot);
      row.appendChild(title);
      row.appendChild(count);
      row.appendChild(actions);
      head.appendChild(row);

      const agentRow = el("div", "col-agent-row");
      const agent = columnAgent(column);
      const chip = el("button", "agent-chip" + (agent ? " filled" : ""));
      chip.type = "button";
      chip.title = agent
        ? "Attached agent: " + agent.name + " — click to change"
        : "No agent attached — click to choose";
      if (agent) {
        chip.appendChild(avatarEl(agent.name, "xs"));
        chip.appendChild(el("span", "chip-label", agent.name));
      } else {
        chip.appendChild(svgIcon("plus"));
        chip.appendChild(el("span", "chip-label", "No agent"));
      }
      chip.addEventListener("click", function (event) {
        event.stopPropagation();
        openColumnAgentMenu(chip, column);
      });
      agentRow.appendChild(chip);
      head.appendChild(agentRow);
      section.appendChild(head);

      const list = el("div", "cards");
      list.dataset.column = column.id;
      if (visible.length === 0) {
        list.appendChild(el("div", "empty", total === 0 ? "No cards" : "No matches"));
      }
      visible.forEach(function (card) {
        list.appendChild(cardElement(card, column));
      });
      section.appendChild(list);

      section.addEventListener("dragover", function (event) {
        event.preventDefault();
        section.classList.add("drop-target");
        updateDropIndicator(event, list);
      });
      section.addEventListener("dragleave", function (event) {
        if (!section.contains(event.relatedTarget)) {
          section.classList.remove("drop-target");
          clearDropIndicators(list);
        }
      });
      section.addEventListener("drop", function (event) {
        event.preventDefault();
        section.classList.remove("drop-target");
        clearDropIndicators(list);
        handleDrop(event, column.id, list);
      });

      fragment.appendChild(section);
    });

    const addTile = el("button", "add-column-tile");
    addTile.type = "button";
    addTile.appendChild(svgIcon("plus"));
    addTile.appendChild(el("span", null, "Add column"));
    addTile.addEventListener("click", function () { openColumnModal(null); });
    fragment.appendChild(addTile);

    els.board.replaceChildren(fragment);
    els.board.scrollLeft = scrollLeft;
    Object.keys(colScrolls).forEach(function (colId) {
      if (!colScrolls[colId]) return;
      els.board.querySelectorAll(".column").forEach(function (col) {
        if (col.dataset.column === colId) {
          const list = col.querySelector(".cards");
          if (list) list.scrollTop = colScrolls[colId];
        }
      });
    });
  }

  function cardElement(card, column) {
    const selected = state.selectedId === card.id;
    const node = el("article", "card" + (selected ? " selected" : ""));
    node.draggable = true;
    node.tabIndex = 0;
    node.dataset.id = card.id;
    node.dataset.source = card.source || "manual";
    node.setAttribute("role", "button");
    node.setAttribute("aria-label", (card.title || "Card") + " — open activity");
    node.setAttribute("aria-pressed", selected ? "true" : "false");

    const top = el("div", "card-top");
    const keyText = cardKeyLabel(card);
    if (card.issue && card.issue.url) {
      const link = el("a", "card-key", keyText || "issue");
      link.href = card.issue.url;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.title = "Open issue";
      link.addEventListener("click", function (event) { event.stopPropagation(); });
      top.appendChild(link);
    } else if (keyText) {
      top.appendChild(el("span", "card-key", keyText));
    } else {
      top.appendChild(el("span", "card-key", shortCardId(card.id)));
    }
    const st = cardStatusInfo(card);
    if (st) top.appendChild(statusPillEl(st));
    node.appendChild(top);

    node.appendChild(el("div", "card-title", card.title || "Untitled"));

    const tags = el("div", "card-tags");
    if (card.priority) tags.appendChild(el("span", "pill " + card.priority, card.priority));
    const labels = Array.isArray(card.labels) ? card.labels : [];
    labels.slice(0, 5).forEach(function (label) {
      tags.appendChild(el("span", "badge", label));
    });
    if (labels.length > 5) tags.appendChild(el("span", "badge", "+" + (labels.length - 5)));
    if (tags.childElementCount) node.appendChild(tags);

    const foot = el("div", "card-foot");
    const agent = columnAgent(column);
    const agentName = card.assignee || (agent ? agent.name : "");
    if (agentName) {
      const chip = el("span", "card-agent");
      chip.appendChild(avatarEl(agentName, "xs"));
      chip.appendChild(el("span", "name", agentName));
      if (card.assignee && agent && card.assignee !== agent.name) {
        chip.title = "Assignee: " + card.assignee + " · Column agent: " + agent.name;
      } else if (card.assignee) {
        chip.title = "Assignee: " + card.assignee;
      } else {
        chip.title = "Column agent: " + agent.name;
      }
      foot.appendChild(chip);
    }
    const stamp = card.updated_at || card.created_at;
    const time = el("span", "card-time", relativeTime(stamp));
    if (stamp) time.title = absoluteTime(stamp);
    foot.appendChild(time);
    node.appendChild(foot);

    node.addEventListener("click", function () { selectCard(card.id); });
    node.addEventListener("keydown", function (event) {
      if (event.key === "Enter" || event.key === " ") {
        event.preventDefault();
        selectCard(card.id);
      }
    });
    node.addEventListener("dragstart", function (event) {
      state.dragging = card.id;
      node.classList.add("dragging");
      if (event.dataTransfer) {
        event.dataTransfer.setData("text/plain", card.id);
        event.dataTransfer.effectAllowed = "move";
      }
    });
    node.addEventListener("dragend", function () {
      state.dragging = null;
      node.classList.remove("dragging");
      document.querySelectorAll(".drop-target").forEach(function (col) {
        col.classList.remove("drop-target");
      });
      clearDropIndicators(document);
      scheduleRender();
    });
    return node;
  }

  function applyLocalMove(cardId, columnID, position) {
    if (!state.board) return;
    const card = findCard(cardId);
    if (!card) return;
    const dest = cards()
      .filter(function (c) { return c.column === columnID && c.id !== cardId; })
      .sort(function (a, b) {
        if (a.position !== b.position) return a.position - b.position;
        return String(a.created_at).localeCompare(String(b.created_at));
      });
    const clamped = Math.max(0, Math.min(position, dest.length));
    card.column = columnID;
    dest.splice(clamped, 0, card);
    dest.forEach(function (c, i) { c.position = i; });
  }

  function handleDrop(event, columnID, list) {
    const id = state.dragging || (event.dataTransfer && event.dataTransfer.getData("text/plain"));
    if (!id) return;
    state.dragging = null;
    document.querySelectorAll(".drop-target").forEach(function (col) {
      col.classList.remove("drop-target");
    });
    clearDropIndicators(document);
    const items = Array.prototype.slice.call(list.querySelectorAll(".card:not(.dragging)"));
    let position = items.length;
    for (let i = 0; i < items.length; i += 1) {
      const rect = items[i].getBoundingClientRect();
      if (event.clientY < rect.top + rect.height / 2) {
        position = i;
        break;
      }
    }
    if (!findCard(id)) return;
    applyLocalMove(id, columnID, position);
    render();
    api("/api/cards/" + encodeURIComponent(id) + "/move", {
      method: "POST",
      body: { column: columnID, position: position },
    })
      .then(function () { return loadBoard(); })
      .catch(function (err) {
        toast("Move failed: " + err.message, "error");
        loadBoard();
      });
  }


  function openColumnAgentMenu(anchor, column) {
    openPopover(anchor, function (pop) {
      pop.appendChild(el("div", "popover-title", "Attached agent"));
      pop.appendChild(popoverItem({
        label: "No agent",
        hint: "Column runs manually",
        checked: !column.agent_id,
        avatar: "—",
        onClick: function () {
          closePopover();
          patchColumnAgent(column, "");
        },
      }));
      agents().forEach(function (agent) {
        pop.appendChild(popoverItem({
          label: agent.name,
          hint: agentSub(agent),
          avatar: agent.name,
          checked: column.agent_id === agent.id,
          onClick: function () {
            closePopover();
            patchColumnAgent(column, agent.id);
          },
        }));
      });
    });
  }

  function openColumnMenu(anchor, column) {
    const list = columns();
    let idx = -1;
    for (let i = 0; i < list.length; i += 1) {
      if (list[i].id === column.id) idx = i;
    }
    openPopover(anchor, function (pop) {
      pop.appendChild(el("div", "popover-title", column.name));
      pop.appendChild(popoverItem({
        label: "Edit column",
        icon: "pencil",
        onClick: function () { closePopover(); openColumnModal(column.id); },
      }));
      pop.appendChild(popoverItem({
        label: "Move left",
        icon: "arrow-left",
        disabled: idx <= 0,
        onClick: function () { closePopover(); moveColumn(column.id, -1); },
      }));
      pop.appendChild(popoverItem({
        label: "Move right",
        icon: "arrow-right",
        disabled: idx < 0 || idx >= list.length - 1,
        onClick: function () { closePopover(); moveColumn(column.id, 1); },
      }));
      pop.appendChild(el("div", "popover-sep"));
      pop.appendChild(popoverItem({
        label: "Delete column",
        icon: "trash",
        danger: true,
        disabled: list.length <= 1,
        onClick: function () { closePopover(); openColumnModal(column.id, { showDelete: true }); },
      }));
    });
  }

  async function patchColumnAgent(column, agentId) {
    try {
      await api("/api/columns/" + encodeURIComponent(column.id), {
        method: "PATCH",
        body: { agent_id: agentId || "" },
      });
      toast(agentId ? "Agent attached" : "Agent detached", "success");
      await loadBoard();
    } catch (err) {
      toast("Failed to update agent: " + err.message, "error");
    }
  }

  async function moveColumn(columnId, delta) {
    const list = columns();
    const ids = list.map(function (c) { return c.id; });
    const idx = ids.indexOf(columnId);
    const target = idx + delta;
    if (idx < 0 || target < 0 || target >= ids.length) return;
    const tmp = ids[idx];
    ids[idx] = ids[target];
    ids[target] = tmp;
    try {
      await api("/api/columns/reorder", { method: "POST", body: { ids: ids } });
      toast("Column moved", "success");
      await loadBoard();
    } catch (err) {
      toast("Move failed: " + err.message, "error");
    }
  }


  function renderRunningView() {
    const root = clear(els.runningView);
    const head = el("div", "view-head");
    const info = el("div");
    info.appendChild(el("h2", "view-title", "Running"));
    info.appendChild(el("p", "view-sub", "Active agent runs and merges across the board."));
    head.appendChild(info);
    root.appendChild(head);

    const active = cards().filter(isCardActive);
    root.appendChild(el("div", "section-label", "Active"));
    if (!active.length) {
      const empty = el("div", "empty-state");
      empty.appendChild(el("strong", null, "Nothing running right now"));
      empty.appendChild(el("span", null, "Start a card from the board or move one into a trigger column."));
      root.appendChild(empty);
    } else {
      const list = el("div", "run-list");
      active.forEach(function (card) { list.appendChild(runRow(card)); });
      root.appendChild(list);
    }

    const recent = cards()
      .filter(function (card) { return !isCardActive(card) && hasFinishedRun(card); })
      .sort(function (a, b) {
        const ta = (a.run && a.run.finished_at) || (a.merge && a.merge.finished_at) || a.updated_at || "";
        const tb = (b.run && b.run.finished_at) || (b.merge && b.merge.finished_at) || b.updated_at || "";
        return String(tb).localeCompare(String(ta));
      })
      .slice(0, 12);
    root.appendChild(el("div", "section-label", "Recent"));
    if (!recent.length) {
      const empty = el("div", "empty-state");
      empty.appendChild(el("strong", null, "No runs yet"));
      empty.appendChild(el("span", null, "Runs appear here once an agent has been triggered."));
      root.appendChild(empty);
    } else {
      const list = el("div", "run-list");
      recent.forEach(function (card) { list.appendChild(runRow(card)); });
      root.appendChild(list);
    }
  }

  function runRow(card) {
    const row = el("button", "run-row");
    row.type = "button";
    const main = el("div", "run-row-main");
    main.appendChild(el("span", "run-row-title", card.title || "Untitled"));
    const metaParts = [
      columnName(card.column),
      activeAgentName(card),
      card.issue && card.issue.key ? card.issue.key : shortCardId(card.id),
    ].filter(Boolean);
    main.appendChild(el("span", "run-row-meta", metaParts.join(" · ")));
    row.appendChild(main);
    const st = cardStatusInfo(card) || statusInfo(card);
    row.appendChild(statusPillEl(st));
    const stamp = (card.run && card.run.finished_at) || (card.merge && card.merge.finished_at) || card.updated_at || card.created_at;
    row.title = absoluteTime(stamp);
    row.addEventListener("click", function () { selectCard(card.id); });
    return row;
  }

  function renderAgentsView() {
    const root = clear(els.agentsView);
    const head = el("div", "view-head");
    const info = el("div");
    info.appendChild(el("h2", "view-title", "Agents"));
    info.appendChild(el("p", "view-sub", "Configure the agents that work cards on this board."));
    head.appendChild(info);
    const actions = el("div", "view-head-actions");
    const newBtn = el("button", "btn btn-primary btn-sm");
    newBtn.type = "button";
    newBtn.appendChild(svgIcon("plus"));
    newBtn.appendChild(document.createTextNode("New agent"));
    newBtn.addEventListener("click", function () { openAgentModal(null); });
    const manageBtn = el("button", "btn btn-outline btn-sm", "Manage agents");
    manageBtn.type = "button";
    manageBtn.addEventListener("click", function () { openAgentModal(null); });
    actions.appendChild(newBtn);
    actions.appendChild(manageBtn);
    head.appendChild(actions);
    root.appendChild(head);

    const list = agents();
    if (!list.length) {
      const empty = el("div", "empty-state");
      empty.appendChild(el("strong", null, "No agents configured"));
      empty.appendChild(el("span", null, "Create an agent to run cards automatically."));
      root.appendChild(empty);
      return;
    }
    const grid = el("div", "agent-view-grid");
    list.forEach(function (agent) {
      const card = el("button", "agent-card");
      card.type = "button";
      const cardHead = el("div", "agent-card-head");
      cardHead.appendChild(avatarEl(agent.name, ""));
      const titles = el("div", "agent-card-titles");
      titles.appendChild(el("div", "agent-card-name", agent.name));
      titles.appendChild(el("div", "agent-card-sub", agentSub(agent)));
      cardHead.appendChild(titles);
      if (agent.builtin) cardHead.appendChild(el("span", "badge builtin", "builtin"));
      card.appendChild(cardHead);
      card.appendChild(el("div", "agent-card-desc", agent.description || "No description provided."));
      const used = columns()
        .filter(function (col) { return col.agent_id === agent.id; })
        .map(function (col) { return col.name; });
      const foot = el("div", "agent-card-foot");
      foot.appendChild(el("span", null, used.length ? "Used in: " + used.join(", ") : "Not attached to a column"));
      foot.appendChild(svgIcon("pencil"));
      card.appendChild(foot);
      card.addEventListener("click", function () { openAgentModal(agent.id); });
      grid.appendChild(card);
    });
    root.appendChild(grid);
  }


  function populateCardColumnSelect(preferred) {
    const sel = els.cardColumn;
    clear(sel);
    const list = columns();
    list.forEach(function (column) {
      const opt = el("option", null, column.name);
      opt.value = column.id;
      sel.appendChild(opt);
    });
    let target = preferred || "";
    if (!target) {
      if (list.some(function (c) { return c.id === "backlog"; })) target = "backlog";
      else if (list.length) target = list[0].id;
    }
    if (target) sel.value = target;
  }

  function openCardModal(cardId, presetColumn) {
    const form = els.cardForm;
    form.reset();
    populateCardColumnSelect(presetColumn);
    const editing = cardId ? findCard(cardId) : null;
    state.modal.cardEditId = editing ? editing.id : null;
    if (editing) {
      els.cardModalEyebrow.textContent = "Card";
      els.cardModalTitle.textContent = "Edit card";
      els.cardSubmit.textContent = "Save changes";
      els.cardDeleteBtn.hidden = false;
      els.cardIssueFields.hidden = true;
      setFieldValue(form, "title", editing.title || "");
      setFieldValue(form, "body", editing.body || "");
      els.cardColumn.value = editing.column || "";
      setFieldValue(form, "priority", editing.priority || "");
      setFieldValue(form, "labels", (editing.labels || []).join(", "));
      setFieldValue(form, "assignee", editing.assignee || "");
    } else {
      els.cardModalEyebrow.textContent = "Board";
      els.cardModalTitle.textContent = "New card";
      els.cardSubmit.textContent = "Add card";
      els.cardDeleteBtn.hidden = true;
      els.cardIssueFields.hidden = false;
    }
    openModal(els.cardModal, '#card-form input[name="title"]');
  }

  async function submitCardForm(event) {
    event.preventDefault();
    const form = els.cardForm;
    const title = fieldValue(form, "title").trim();
    if (!title) {
      toast("Title is required", "error");
      return;
    }
    const payload = {
      title: title,
      body: fieldValue(form, "body"),
      column: els.cardColumn.value,
      priority: fieldValue(form, "priority"),
      labels: splitLabels(fieldValue(form, "labels")),
      assignee: fieldValue(form, "assignee").trim(),
    };
    els.cardSubmit.disabled = true;
    try {
      if (state.modal.cardEditId) {
        const updated = await api("/api/cards/" + encodeURIComponent(state.modal.cardEditId), {
          method: "PATCH",
          body: payload,
        });
        if (updated && updated.id) updateLocalCard(updated);
        toast("Card saved", "success");
      } else {
        const repo = fieldValue(form, "issue_repo").trim();
        const number = parseInt(fieldValue(form, "issue_number"), 10) || 0;
        if (repo || number > 0) payload.issue = { repo: repo, number: number > 0 ? number : 0, url: "" };
        const created = await api("/api/cards", { method: "POST", body: payload });
        if (created && created.id) updateLocalCard(created);
        toast("Card added", "success");
      }
      closeModal(els.cardModal);
      await loadBoard();
    } catch (err) {
      toast("Save failed: " + err.message, "error");
    } finally {
      els.cardSubmit.disabled = false;
    }
  }

  async function deleteCard(id) {
    if (!id) return;
    if (!window.confirm("Delete this card?")) return;
    try {
      await api("/api/cards/" + encodeURIComponent(id), { method: "DELETE" });
      if (state.selectedId === id) closePanel();
      closeModal(els.cardModal);
      toast("Card deleted", "success");
      await loadBoard();
    } catch (err) {
      toast("Delete failed: " + err.message, "error");
    }
  }


  function populateColumnAgentSelect(value) {
    clear(els.columnAgent);
    const none = el("option", null, "No agent");
    none.value = "";
    els.columnAgent.appendChild(none);
    agents().forEach(function (agent) {
      const opt = el("option", null, agent.name + " (" + agentSub(agent) + ")");
      opt.value = agent.id;
      els.columnAgent.appendChild(opt);
    });
    els.columnAgent.value = value || "";
  }

  function populateColumnOnSuccessSelect(selfId, value) {
    clear(els.columnOnSuccess);
    const none = el("option", null, "None");
    none.value = "";
    els.columnOnSuccess.appendChild(none);
    columns().forEach(function (column) {
      if (selfId && column.id === selfId) return;
      const opt = el("option", null, column.name);
      opt.value = column.id;
      els.columnOnSuccess.appendChild(opt);
    });
    els.columnOnSuccess.value = value || "";
  }

  function updateColumnMoveButtons() {
    const id = state.modal.columnEditId;
    const list = columns();
    let idx = -1;
    for (let i = 0; i < list.length; i += 1) {
      if (list[i].id === id) idx = i;
    }
    els.columnMoveLeft.disabled = idx <= 0;
    els.columnMoveRight.disabled = idx < 0 || idx >= list.length - 1;
  }

  function openColumnModal(columnId, opts) {
    opts = opts || {};
    const editing = columnId ? findColumn(columnId) : null;
    state.modal.columnEditId = editing ? editing.id : null;
    const form = els.columnForm;
    form.reset();
    populateColumnAgentSelect(editing ? editing.agent_id || "" : "");
    populateColumnOnSuccessSelect(editing ? editing.id : null, editing ? editing.on_success || "" : "");
    els.columnModalTitle.textContent = editing ? "Edit column" : "New column";
    els.columnSubmit.textContent = editing ? "Save changes" : "Add column";
    els.columnOrderRow.hidden = !editing;
    els.columnDeleteBtn.hidden = !editing;
    els.columnDeleteConfirm.hidden = true;
    if (editing) {
      setFieldValue(form, "name", editing.name || "");
      setFieldValue(form, "wip", editing.wip ? String(editing.wip) : "");
      formField(form, "trigger").checked = !!editing.trigger;
      formField(form, "worktree").checked = !!editing.worktree;
      formField(form, "merge").checked = !!editing.merge;
      formField(form, "terminal").checked = !!editing.terminal;
      updateColumnMoveButtons();
      if (opts.showDelete) showColumnDeleteConfirm();
    }
    openModal(els.columnModal, '#column-form input[name="name"]');
  }

  function showColumnDeleteConfirm() {
    const id = state.modal.columnEditId;
    if (!id) return;
    const others = columns().filter(function (c) { return c.id !== id; });
    if (!others.length) {
      toast("Cannot delete the last column", "error");
      return;
    }
    clear(els.columnMoveTo);
    others.forEach(function (column) {
      const opt = el("option", null, column.name);
      opt.value = column.id;
      els.columnMoveTo.appendChild(opt);
    });
    els.columnMoveTo.value = others[0].id;
    const count = cards().filter(function (c) { return c.column === id; }).length;
    const text = els.columnDeleteConfirm.querySelector(".danger-text");
    if (text) {
      text.textContent = count
        ? "Delete this column? " + count + " card" + (count === 1 ? "" : "s") + " will be moved to the column below."
        : "Delete this column? It has no cards.";
    }
    els.columnDeleteConfirm.hidden = false;
  }

  async function submitColumnForm(event) {
    event.preventDefault();
    const form = els.columnForm;
    const name = fieldValue(form, "name").trim();
    if (!name) {
      toast("Column name is required", "error");
      return;
    }
    const wipRaw = parseInt(fieldValue(form, "wip"), 10);
    const payload = {
      name: name,
      agent_id: els.columnAgent.value || "",
      trigger: !!formField(form, "trigger").checked,
      worktree: !!formField(form, "worktree").checked,
      merge: !!formField(form, "merge").checked,
      on_success: els.columnOnSuccess.value || "",
      terminal: !!formField(form, "terminal").checked,
      wip: isNaN(wipRaw) || wipRaw < 0 ? 0 : wipRaw,
    };
    els.columnSubmit.disabled = true;
    try {
      if (state.modal.columnEditId) {
        await api("/api/columns/" + encodeURIComponent(state.modal.columnEditId), {
          method: "PATCH",
          body: payload,
        });
        toast("Column saved", "success");
      } else {
        await api("/api/columns", { method: "POST", body: payload });
        toast("Column added", "success");
      }
      closeModal(els.columnModal);
      await loadBoard();
    } catch (err) {
      toast("Save failed: " + err.message, "error");
    } finally {
      els.columnSubmit.disabled = false;
    }
  }

  async function deleteColumnConfirmed() {
    const id = state.modal.columnEditId;
    if (!id) return;
    const moveTo = els.columnMoveTo.value || "";
    els.columnDeleteConfirmBtn.disabled = true;
    try {
      const path = "/api/columns/" + encodeURIComponent(id) + (moveTo ? "?move_to=" + encodeURIComponent(moveTo) : "");
      await api(path, { method: "DELETE" });
      closeModal(els.columnModal);
      toast("Column deleted", "success");
      await loadBoard();
    } catch (err) {
      toast("Delete failed: " + err.message, "error");
    } finally {
      els.columnDeleteConfirmBtn.disabled = false;
    }
  }

  async function moveColumnFromModal(delta) {
    const id = state.modal.columnEditId;
    if (!id) return;
    closeModal(els.columnModal);
    await moveColumn(id, delta);
  }


  function populateAgentDatalists() {
    clear(els.agentProviderList);
    clear(els.agentModelList);
    const pSeen = {};
    const mSeen = {};
    function addOption(list, seen, raw) {
      const value = String(raw || "").trim();
      if (!value || seen[value]) return;
      seen[value] = true;
      const opt = document.createElement("option");
      opt.value = value;
      list.appendChild(opt);
    }
    const configured = state.config && Array.isArray(state.config.agent_providers) ? state.config.agent_providers : [];
    configured.forEach(function (name) { addOption(els.agentProviderList, pSeen, name); });
    agents().forEach(function (agent) {
      addOption(els.agentProviderList, pSeen, agent.provider);
      addOption(els.agentModelList, mSeen, agent.model);
    });
  }

  function renderAgentManagerList() {
    const root = clear(els.agentManagerList);
    const list = agents();
    if (!list.length) {
      root.appendChild(el("div", "side-empty", "No agents yet"));
      return;
    }
    list.forEach(function (agent) {
      const item = el("button", "agent-list-item" + (agent.id === state.modal.agentEditId ? " active" : ""));
      item.type = "button";
      item.appendChild(avatarEl(agent.name, "sm"));
      const main = el("span", "agent-item-main");
      const nameRow = el("span", "agent-item-name");
      nameRow.appendChild(el("span", "name", agent.name));
      if (agent.builtin) nameRow.appendChild(el("span", "badge builtin", "builtin"));
      main.appendChild(nameRow);
      main.appendChild(el("span", "agent-item-sub", agentSub(agent)));
      item.appendChild(main);
      item.addEventListener("click", function () {
        state.modal.agentEditId = agent.id;
        renderAgentManagerList();
        loadAgentForm(agent);
      });
      root.appendChild(item);
    });
  }

  function loadAgentForm(agent) {
    const form = els.agentForm;
    form.reset();
    els.agentBuiltinBadge.hidden = !(agent && agent.builtin);
    els.agentDeleteBtn.hidden = !agent;
    els.agentFormTitle.textContent = agent ? "Edit agent" : "New agent";
    els.agentSubmit.textContent = agent ? "Save changes" : "Create agent";
    if (agent) {
      setFieldValue(form, "name", agent.name || "");
      setFieldValue(form, "description", agent.description || "");
      setFieldValue(form, "provider", agent.provider || "");
      setFieldValue(form, "model", agent.model || "");
      setFieldValue(form, "prompt", agent.prompt || "");
    }
  }

  function refreshAgentModal() {
    populateAgentDatalists();
    renderAgentManagerList();
    const agent = state.modal.agentEditId ? findAgent(state.modal.agentEditId) : null;
    if (!agent) state.modal.agentEditId = null;
    loadAgentForm(agent);
  }

  function openAgentModal(agentId) {
    const exists = agentId && findAgent(agentId);
    state.modal.agentEditId = exists ? agentId : null;
    refreshAgentModal();
    openModal(els.agentModal, '#agent-form input[name="name"]');
  }

  async function submitAgentForm(event) {
    event.preventDefault();
    const form = els.agentForm;
    const name = fieldValue(form, "name").trim();
    if (!name) {
      toast("Agent name is required", "error");
      return;
    }
    const payload = {
      name: name,
      description: fieldValue(form, "description").trim(),
      provider: fieldValue(form, "provider").trim(),
      model: fieldValue(form, "model").trim(),
      prompt: fieldValue(form, "prompt"),
    };
    const editingId = state.modal.agentEditId;
    const beforeIds = {};
    agents().forEach(function (agent) { beforeIds[agent.id] = true; });
    els.agentSubmit.disabled = true;
    try {
      let saved;
      if (editingId) {
        saved = await api("/api/agents/" + encodeURIComponent(editingId), {
          method: "PATCH",
          body: payload,
        });
      } else {
        saved = await api("/api/agents", { method: "POST", body: payload });
      }
      let savedId = saved && saved.id ? saved.id : editingId;
      toast("Agent saved", "success");
      await loadBoard();
      if (!savedId) {
        const added = agents().filter(function (agent) { return !beforeIds[agent.id]; });
        if (added.length === 1) {
          savedId = added[0].id;
        } else if (added.length > 1) {
          let match = null;
          for (let i = 0; i < added.length; i += 1) {
            if (added[i].name === name) match = added[i];
          }
          savedId = (match || added[added.length - 1]).id;
        }
      }
      state.modal.agentEditId = savedId || null;
      refreshAgentModal();
    } catch (err) {
      toast("Save failed: " + err.message, "error");
    } finally {
      els.agentSubmit.disabled = false;
    }
  }

  async function deleteAgentFromModal() {
    const id = state.modal.agentEditId;
    if (!id) return;
    const agent = findAgent(id);
    const label = agent ? '"' + agent.name + '"' : "this agent";
    if (!window.confirm("Delete agent " + label + "? Columns using it will have no attached agent.")) return;
    try {
      await api("/api/agents/" + encodeURIComponent(id), { method: "DELETE" });
      state.modal.agentEditId = null;
      toast("Agent deleted", "success");
      await loadBoard();
      refreshAgentModal();
    } catch (err) {
      toast("Delete failed: " + err.message, "error");
    }
  }


  const PANEL_RUN_STATUS_CLASS = {
    running: "running",
    queued: "queued",
    succeeded: "success",
    failed: "failed",
    cancelled: "cancelled",
  };

  const PANEL_RUN_AVATAR_CLASS = {
    running: "running",
    queued: "running",
    succeeded: "succeeded",
    failed: "failed",
  };

  function selectCard(id) {
    if (!id || !findCard(id)) return;
    if (state.selectedId === id) {
      els.activityPanel.hidden = false;
      syncResponsiveChrome();
      return;
    }
    state.selectedId = id;
    resetPanelState();
    closePopover();
    render();
  }

  function resetPanelState() {
    stopRawLogTimer();
    state.rawLogOpen = false;
    state.rawLogText = null;
    state.rawLogCardId = null;
    state.panelSig = "";
    state.panel = null;
  }

  function closePanel() {
    state.selectedId = null;
    resetPanelState();
    els.activityPanel.hidden = true;
    clear(els.activityPanel);
    syncResponsiveChrome();
    scheduleRender();
  }

  function buildPanelSkeleton(card) {
    const root = clear(els.activityPanel);
    const header = el("header", "panel-head");
    const timeline = el("div", "panel-timeline");
    timeline.tabIndex = 0;
    const form = el("form", "panel-composer");
    const box = el("div", "composer-box");
    const textarea = el("textarea");
    textarea.rows = 1;
    textarea.placeholder = "Leave a comment...";
    textarea.setAttribute("aria-label", "Leave a comment");
    const send = el("button", "composer-send", "Send");
    send.type = "submit";
    box.appendChild(textarea);
    box.appendChild(send);
    form.appendChild(box);
    form.appendChild(el("div", "composer-hint", "Ctrl+Enter to send"));
    form.addEventListener("submit", function (event) {
      event.preventDefault();
      submitComment();
    });
    textarea.addEventListener("keydown", function (event) {
      if (event.key === "Enter" && (event.ctrlKey || event.metaKey)) {
        event.preventDefault();
        submitComment();
      }
    });
    root.appendChild(header);
    root.appendChild(timeline);
    root.appendChild(form);
    state.panel = {
      cardId: card.id,
      header: header,
      timeline: timeline,
      form: form,
      textarea: textarea,
      send: send,
    };
  }

  function panelSignature(card) {
    const parts = [];
    parts.push(card.id, card.title || "", card.body || "", card.column || "", card.priority || "",
      (card.labels || []).join(","), card.assignee || "");
    parts.push(card.run && card.run.status || "", card.run && card.run.error || "");
    parts.push(card.merge && card.merge.status || "", card.merge && card.merge.error || "");
    parts.push("rl:" + (state.rawLogOpen ? "1" : "0") + ":" + (state.rawLogCardId || ""));
    const acts = Array.isArray(card.activity) ? card.activity : [];
    parts.push("n=" + acts.length);
    for (let i = 0; i < acts.length; i += 1) {
      const a = acts[i];
      if (!a) continue;
      parts.push([
        a.id || "",
        a.kind || "",
        a.status || "",
        a.text || "",
        a.error || "",
        a.agent_name || "",
        a.provider || "",
        a.model || "",
        a.branch || "",
        a.commit || "",
        a.from_column || "",
        a.to_column || "",
        a.exit_code == null ? "" : String(a.exit_code),
        a.diff ? [a.diff.files || 0, a.diff.insertions || 0, a.diff.deletions || 0, a.diff.commits || 0].join(",") : "",
        a.created_at || "",
        a.updated_at || "",
      ].join("~"));
    }
    return parts.join("|");
  }

  function renderActivityPanel() {
    const card = state.selectedId ? findCard(state.selectedId) : null;
    if (!card) {
      if (state.selectedId) closePanel();
      else els.activityPanel.hidden = true;
      return;
    }
    els.activityPanel.hidden = false;
    if (!state.panel || state.panel.cardId !== card.id) buildPanelSkeleton(card);
    const sig = panelSignature(card);
    if (sig === state.panelSig) return;
    state.panelSig = sig;
    renderPanelHeader(card);
    renderTimeline(card);
  }

  function forceRenderActivityPanel() {
    if (!state.selectedId) return;
    state.panelSig = "";
    renderActivityPanel();
  }

  function panelActionButton(label, iconName, className, onClick) {
    const btn = el("button", "btn " + className);
    btn.type = "button";
    if (iconName) btn.appendChild(svgIcon(iconName));
    btn.appendChild(document.createTextNode(label));
    btn.addEventListener("click", onClick);
    return btn;
  }

  function renderPanelHeader(card) {
    const header = clear(state.panel.header);
    const board = state.board;

    const top = el("div", "panel-top");
    const crumb = el("div", "crumb");
    const repoLabel = (board && board.repo) || (state.config && state.config.workdir ? baseName(state.config.workdir) : "") || (board && board.name) || "workspace";
    const repoNode = el("span", "crumb-repo", repoLabel);
    repoNode.title = repoLabel;
    const keyLabel = cardKeyLabel(card) || shortCardId(card.id);
    crumb.appendChild(repoNode);
    crumb.appendChild(el("span", "crumb-sep", "/"));
    crumb.appendChild(el("span", "crumb-key", keyLabel));
    const closeBtn = el("button", "icon");
    closeBtn.type = "button";
    closeBtn.setAttribute("aria-label", "Close activity panel");
    closeBtn.title = "Close panel";
    closeBtn.textContent = "×";
    closeBtn.addEventListener("click", closePanel);
    top.appendChild(crumb);
    top.appendChild(closeBtn);
    header.appendChild(top);

    const info = statusInfo(card);
    const titleRow = el("div", "panel-title-row");
    titleRow.appendChild(el("h2", "panel-title", card.title || "Untitled"));
    titleRow.appendChild(statusPillEl(info));
    header.appendChild(titleRow);

    const run = card.run || {};
    const merge = card.merge || {};
    const runActive = run.status === "running" || run.status === "queued";
    const col = findColumn(card.column);
    const actions = el("div", "panel-actions");

    if (runActive) {
      actions.appendChild(panelActionButton("Cancel", "stop", "btn-danger", function () { cardAction("cancel"); }));
    } else if (col && (col.agent_id || col.trigger)) {
      const retryMode = run.status === "failed" || run.status === "cancelled";
      actions.appendChild(panelActionButton(
        retryMode ? "Retry" : "Run",
        "play",
        "btn-outline",
        function () { cardAction(retryMode ? "retry" : "run"); }
      ));
    }
    if (col && col.merge) {
      if (merge.status === "failed") {
        actions.appendChild(panelActionButton("Merge retry", "refresh", "btn-outline", function () { cardAction("merge"); }));
      } else if (merge.status !== "running" && merge.status !== "succeeded") {
        actions.appendChild(panelActionButton("Merge", "merge", "btn-outline", function () { cardAction("merge"); }));
      }
    }
    actions.appendChild(el("span", "spacer"));
    actions.appendChild(panelActionButton("Edit", "pencil", "btn-outline", function () { openCardModal(card.id); }));
    actions.appendChild(panelActionButton("Delete", "trash", "btn-danger", function () { deleteCard(card.id); }));
    header.appendChild(actions);

    const meta = el("div", "panel-meta");
    if (col) {
      const chip = el("span", "meta-chip");
      chip.appendChild(el("span", "side-col-dot " + colFlagClass(col)));
      chip.appendChild(el("span", "chip-text", col.name));
      meta.appendChild(chip);
    }
    if (card.priority) meta.appendChild(el("span", "pill " + card.priority, card.priority));
    (card.labels || []).forEach(function (label) {
      meta.appendChild(el("span", "badge", label));
    });
    const agent = columnAgent(col);
    if (agent) {
      const chip = el("span", "meta-chip");
      chip.appendChild(avatarEl(agent.name));
      chip.appendChild(el("span", "chip-text", agent.name));
      chip.title = "Column agent · " + agentSub(agent);
      meta.appendChild(chip);
    }
    if (card.assignee) {
      const chip = el("span", "meta-chip");
      chip.appendChild(el("span", "chip-text", "Assignee: " + card.assignee));
      meta.appendChild(chip);
    }
    if (card.context && card.context.branch) {
      const chip = el("span", "meta-chip");
      chip.appendChild(svgIcon("branch"));
      chip.appendChild(el("span", "chip-text", card.context.branch));
      chip.title = card.context.path || card.context.branch;
      meta.appendChild(chip);
    }
    if (card.issue && card.issue.url) {
      const link = el("a", "meta-chip");
      link.href = card.issue.url;
      link.target = "_blank";
      link.rel = "noopener noreferrer";
      link.appendChild(el("span", "chip-text", "Issue"));
      link.appendChild(svgIcon("external"));
      link.title = "Open issue";
      meta.appendChild(link);
    }
    header.appendChild(meta);
  }

  function renderTimeline(card) {
    const timeline = state.panel.timeline;
    const prevTop = timeline.scrollTop;
    const nearBottom = timeline.scrollHeight - timeline.clientHeight - timeline.scrollTop < 70;
    const hadContent = timeline.childElementCount > 0;
    clear(timeline);

    const frag = document.createDocumentFragment();
    const hasBody = !!(card.body && String(card.body).trim());
    if (hasBody) {
      const desc = el("div", "desc-card");
      desc.appendChild(el("span", "desc-label", "Description"));
      desc.appendChild(el("div", "desc-text", card.body));
      frag.appendChild(desc);
    }

    const acts = Array.isArray(card.activity) ? card.activity : [];
    let lastRunIndex = -1;
    for (let i = 0; i < acts.length; i += 1) {
      if (acts[i] && acts[i].kind === "run") lastRunIndex = i;
    }
    if (!acts.length) {
      if (!hasBody) {
        const empty = el("div", "timeline-empty");
        empty.appendChild(el("div", null, "No activity yet"));
        empty.appendChild(el("div", null, "Run the agent or leave a comment below."));
        frag.appendChild(empty);
      }
    }
    acts.forEach(function (activity, index) {
      if (!activity || typeof activity !== "object") return;
      let node = null;
      if (activity.kind === "comment") node = commentEl(activity);
      else if (activity.kind === "run") node = runEl(card, activity, index === lastRunIndex);
      else node = systemRowEl(card, activity);
      if (node) frag.appendChild(node);
    });
    const actsText = acts.map(function (a) {
      return ((a && a.text) || "") + " " + ((a && a.error) || "");
    }).join("\n");
    const run = card.run || {};
    const merge = card.merge || {};
    if (run.status === "failed" && run.error && actsText.indexOf(run.error) < 0) {
      frag.appendChild(systemRowEl(card, {
        kind: "error",
        text: "Run failed: " + run.error,
        created_at: run.finished_at || card.updated_at,
      }));
    }
    if (merge.status === "failed" && merge.error && actsText.indexOf(merge.error) < 0) {
      frag.appendChild(systemRowEl(card, {
        kind: "merge",
        status: "failed",
        text: "Merge failed: " + merge.error,
        created_at: merge.finished_at || card.updated_at,
      }));
    }
    timeline.appendChild(frag);

    if (!hadContent) {
      const active = isCardActive(card);
      if (active || acts.length > 2) timeline.scrollTop = timeline.scrollHeight;
      else timeline.scrollTop = 0;
    } else if (nearBottom) {
      timeline.scrollTop = timeline.scrollHeight;
    } else {
      timeline.scrollTop = prevTop;
    }
  }

  function commentEl(activity) {
    const wrap = el("div", "msg user");
    const bubble = el("div", "bubble");
    const head = el("div", "bubble-head");
    const author = activity.author && activity.author !== "user" ? activity.author : "You";
    head.appendChild(el("span", "msg-author", author));
    const time = el("span", "msg-time", relativeTime(activity.created_at));
    time.title = absoluteTime(activity.created_at);
    head.appendChild(time);
    bubble.appendChild(head);
    const body = el("div", "msg-body");
    renderRichText(body, activity.text || "");
    bubble.appendChild(body);
    wrap.appendChild(bubble);
    const userAvatar = el("span", "avatar sm user");
    userAvatar.appendChild(svgIcon("user"));
    userAvatar.setAttribute("aria-hidden", "true");
    wrap.appendChild(userAvatar);
    return wrap;
  }

  function diffCardEl(diff) {
    const wrap = el("div", "diff-card");
    const files = diff.files || 0;
    const filesEl = el("span", "diff-files", files + " file" + (files === 1 ? "" : "s") + " changed");
    wrap.appendChild(filesEl);
    wrap.appendChild(el("span", "diff-add", "+" + (diff.insertions || 0)));
    wrap.appendChild(el("span", "diff-del", "-" + (diff.deletions || 0)));
    if (diff.commits) wrap.appendChild(el("span", "diff-commits", diff.commits + " commit" + (diff.commits === 1 ? "" : "s")));
    return wrap;
  }

  function rawLogSection(card) {
    const wrap = el("div", "raw-log");
    const head = el("div", "raw-log-head");
    head.appendChild(el("span", null, "Raw log"));
    const refresh = el("button", "mini-btn", "Refresh");
    refresh.type = "button";
    refresh.addEventListener("click", function () { refreshRawLog(false); });
    head.appendChild(refresh);
    wrap.appendChild(head);
    const pre = el("pre", "raw-log-pre");
    if (state.rawLogCardId === card.id && state.rawLogText != null) {
      pre.textContent = state.rawLogText || "(no log yet)";
    } else {
      pre.textContent = "Loading log…";
    }
    wrap.appendChild(pre);
    return wrap;
  }

  function runEl(card, activity, isLatest) {
    const status = activity.status || "running";
    const name = activity.agent_name || activeAgentName(card);
    const wrap = el("div", "msg agent");
    const avatarExtra = "sm" + (PANEL_RUN_AVATAR_CLASS[status] ? " " + PANEL_RUN_AVATAR_CLASS[status] : "");
    wrap.appendChild(avatarEl(name, avatarExtra));

    const bubble = el("div", "bubble" + (status === "running" || status === "queued" ? " running" : status === "failed" ? " failed" : ""));
    const head = el("div", "bubble-head");
    head.appendChild(el("span", "msg-author", name));
    head.appendChild(statusPillEl({ cls: PANEL_RUN_STATUS_CLASS[status] || "idle", text: status }));
    const providerModel = [activity.provider, activity.model].filter(Boolean).join(" / ");
    if (providerModel) {
      const meta = el("span", "msg-meta", providerModel);
      head.appendChild(meta);
    }
    const stamp = activity.created_at || activity.updated_at;
    const time = el("span", "msg-time", relativeTime(stamp));
    time.title = absoluteTime(stamp);
    head.appendChild(time);
    bubble.appendChild(head);

    if (activity.text) {
      const body = el("div", "msg-body");
      renderRichText(body, activity.text);
      bubble.appendChild(body);
    }

    const active = status === "running" || status === "queued";
    if (active) {
      const stream = el("pre", "run-stream");
      if (activity.run_id) stream.dataset.runId = activity.run_id;
      const buf = activity.run_id ? state.logBuffers.get(activity.run_id) : null;
      if (buf && buf.text) {
        stream.textContent = buf.text;
      } else {
        stream.textContent = status === "queued" ? "Queued…" : "Waiting for output…";
        stream.classList.add("placeholder");
        stream.dataset.placeholder = "1";
      }
      bubble.appendChild(stream);
    }

    if (activity.error) {
      bubble.appendChild(el("div", "error-block", activity.error));
    } else if (status === "failed" && typeof activity.exit_code === "number" && activity.exit_code !== 0) {
      bubble.appendChild(el("div", "error-block", "Exit code " + activity.exit_code));
    }

    if (activity.diff) bubble.appendChild(diffCardEl(activity.diff));

    if (activity.prompt) {
      const details = el("details", "prompt-details");
      details.appendChild(el("summary", null, "Prompt"));
      details.appendChild(el("pre", "prompt-pre", activity.prompt));
      bubble.appendChild(details);
    }

    const foot = el("div", "bubble-foot");
    if (activity.branch) {
      const chip = el("span", "meta-chip");
      chip.appendChild(svgIcon("branch"));
      chip.appendChild(el("span", "chip-text", activity.branch));
      foot.appendChild(chip);
    }
    if (isLatest && activity.run_id) {
      const rawBtn = el("button", "mini-btn", state.rawLogOpen && state.rawLogCardId === card.id ? "Hide raw log" : "Raw log");
      rawBtn.type = "button";
      rawBtn.setAttribute("aria-expanded", state.rawLogOpen && state.rawLogCardId === card.id ? "true" : "false");
      rawBtn.addEventListener("click", function () { toggleRawLog(card.id); });
      foot.appendChild(rawBtn);
    }
    if (foot.childElementCount) bubble.appendChild(foot);

    if (isLatest && activity.run_id && state.rawLogOpen && state.rawLogCardId === card.id) {
      bubble.appendChild(rawLogSection(card));
    }

    wrap.appendChild(bubble);
    return wrap;
  }

  function findStreamPre(runId) {
    if (!state.panel) return null;
    const list = state.panel.timeline.querySelectorAll("pre.run-stream");
    for (let i = 0; i < list.length; i += 1) {
      if (list[i].dataset.runId === runId) return list[i];
    }
    return null;
  }

  function systemRowEl(card, activity) {
    const kind = activity.kind || "status";
    const status = activity.status || "";
    let iconName = "arrow-right";
    let cls = "";
    let text = String(activity.text || "").trim();

    if (status === "running") cls = "running";
    else if (status === "succeeded") cls = "succeeded";
    else if (status === "failed") cls = "failed";

    if (kind === "status") {
      iconName = "arrow-right";
      if (!text) {
        if (activity.from_column || activity.to_column) {
          text = "Moved from " + (columnName(activity.from_column) || "?") + " to " + (columnName(activity.to_column) || "?");
        } else {
          text = "Status updated";
        }
      }
    } else if (kind === "handoff") {
      iconName = "bot";
      if (!text) text = activity.agent_name ? "Handed to " + activity.agent_name : "Handed to agent";
    } else if (kind === "worktree") {
      iconName = "branch";
      if (!text) text = activity.branch ? "Worktree " + activity.branch : "Worktree updated";
      if (status === "failed" || activity.error) cls = "failed";
      if (activity.error && text.indexOf(activity.error) < 0) text += " — " + activity.error;
    } else if (kind === "merge") {
      iconName = "merge";
      if (!text) {
        text = status === "running" ? "Merging changes"
          : status === "succeeded" ? "Merged changes"
            : status === "failed" ? "Merge failed" : "Merge";
      }
      if (activity.error && text.indexOf(activity.error) < 0) text += " — " + activity.error;
      if (status === "failed") cls = "failed";
      else if (status === "succeeded") cls = "succeeded";
      else if (status === "running") cls = "running";
      else if (activity.error) cls = "error";
    } else if (kind === "error") {
      iconName = "alert";
      cls = "error";
      if (!text) text = activity.error || "Something went wrong";
    } else if (!text) {
      text = kind;
    }

    const row = el("div", "sys-row sys-" + kind + (cls ? " " + cls : ""));
    const iconBox = el("span", "sys-icon");
    iconBox.appendChild(svgIcon(iconName));
    row.appendChild(iconBox);
    row.appendChild(el("span", "sys-text", text));
    const stamp = activity.created_at || activity.updated_at;
    if (stamp) {
      const time = el("span", "sys-time", relativeTime(stamp));
      time.title = absoluteTime(stamp);
      row.appendChild(time);
    }
    return row;
  }

  function toggleRawLog(cardId) {
    if (state.selectedId !== cardId) return;
    state.rawLogCardId = cardId;
    state.rawLogOpen = !state.rawLogOpen;
    if (state.rawLogOpen) {
      state.rawLogText = null;
      forceRenderActivityPanel();
      refreshRawLog(false);
      startRawLogTimer(cardId);
    } else {
      stopRawLogTimer();
      forceRenderActivityPanel();
    }
  }

  function stopRawLogTimer() {
    if (state.rawLogTimer) {
      window.clearInterval(state.rawLogTimer);
      state.rawLogTimer = null;
    }
  }

  function startRawLogTimer(cardId) {
    stopRawLogTimer();
    state.rawLogTimer = window.setInterval(function () {
      if (!state.rawLogOpen || state.selectedId !== cardId) {
        stopRawLogTimer();
        return;
      }
      const card = findCard(cardId);
      if (!card) {
        stopRawLogTimer();
        return;
      }
      const active = isCardActive(card);
      if (!active) {
        stopRawLogTimer();
        return;
      }
      refreshRawLog(true);
    }, 2000);
  }

  async function refreshRawLog(silent) {
    const cardId = state.selectedId;
    if (!cardId || !state.rawLogOpen) return;
    try {
      const text = await api("/api/cards/" + encodeURIComponent(cardId) + "/log?tail=250");
      if (state.selectedId !== cardId || !state.rawLogOpen) return;
      state.rawLogText = text || "";
      const pre = state.panel && state.panel.timeline.querySelector(".raw-log-pre");
      if (pre) {
        const atBottom = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 20;
        pre.textContent = state.rawLogText || "(no log yet)";
        if (atBottom) pre.scrollTop = pre.scrollHeight;
      }
    } catch (err) {
      if (!silent) toast("Cannot load log: " + err.message, "error");
      const pre = state.panel && state.panel.timeline.querySelector(".raw-log-pre");
      if (pre && state.rawLogText == null) pre.textContent = "Log unavailable";
    }
  }

  async function submitComment() {
    const id = state.selectedId;
    if (!id || !state.panel) return;
    const textarea = state.panel.textarea;
    const text = textarea.value.trim();
    if (!text) {
      textarea.focus();
      return;
    }
    const send = state.panel.send;
    send.disabled = true;
    try {
      const card = await api("/api/cards/" + encodeURIComponent(id) + "/comments", {
        method: "POST",
        body: { text: text },
      });
      if (state.panel && state.panel.textarea === textarea) textarea.value = "";
      if (card && card.id) updateLocalCard(card);
      scheduleRender();
    } catch (err) {
      toast("Comment failed: " + err.message, "error");
    } finally {
      send.disabled = false;
    }
  }

  async function cardAction(action) {
    const id = state.selectedId;
    if (!id) return;
    try {
      const card = await api("/api/cards/" + encodeURIComponent(id) + "/" + action, { method: "POST" });
      if (card && card.id) updateLocalCard(card);
      const labels = { run: "Run requested", retry: "Retry requested", cancel: "Run cancelled", merge: "Merge requested" };
      toast(labels[action] || (action + " requested"), "success");
      scheduleRender();
    } catch (err) {
      toast(action + " failed: " + err.message, "error");
    }
  }


  function populateSyncProviders() {
    const select = els.syncProvider;
    const current = select.value;
    clear(select);
    const all = el("option", null, "All providers");
    all.value = "all";
    select.appendChild(all);
    providers().forEach(function (info) {
      const opt = el("option", null, info.label || info.id);
      opt.value = info.id;
      select.appendChild(opt);
    });
    let found = false;
    Array.prototype.forEach.call(select.options, function (option) {
      if (option.value === current) found = true;
    });
    if (current && found) select.value = current;
  }

  function updateSyncProviderPanel() {
    const provider = els.syncProvider.value || "all";
    const info = provider === "all" ? null : providerInfo(provider);
    const unavailable = !!(info && info.available === false);
    els.syncDetail.textContent = unavailable
      ? info.detail || providerLabel(provider) + " sync is unavailable in this environment."
      : "";
    els.syncDetail.hidden = !unavailable;
    els.syncSubmit.disabled = unavailable;
  }

  function openSyncModal() {
    populateSyncProviders();
    if (state.config) {
      const form = els.syncForm;
      const labelsField = formField(form, "labels");
      const stateField = formField(form, "state");
      const limitField = formField(form, "limit");
      const queryField = formField(form, "query");
      if (labelsField && !labelsField.value) labelsField.value = (state.config.sync_labels || []).join(", ");
      if (stateField && !stateField.value) stateField.value = state.config.sync_state || "";
      if (limitField && !limitField.value && state.config.sync_limit) limitField.value = state.config.sync_limit;
      if (queryField && !queryField.value) queryField.value = "";
    }
    const currentInfo = providerInfo(els.syncProvider.value);
    if (currentInfo && currentInfo.available === false && els.syncProvider.value !== "all") {
      const list = providers();
      for (let i = 0; i < list.length; i += 1) {
        if (list[i].available !== false) {
          els.syncProvider.value = list[i].id;
          break;
        }
      }
    }
    updateSyncProviderPanel();
    els.syncResult.textContent = "";
    openModal(els.syncModal, els.syncSubmit.disabled ? ".icon" : '#sync-form input[name="labels"]');
  }

  async function submitSyncForm(event) {
    event.preventDefault();
    if (els.syncSubmit.disabled) return;
    const form = els.syncForm;
    const provider = fieldValue(form, "provider").trim() || "all";
    const payload = {
      provider: provider,
      labels: splitLabels(fieldValue(form, "labels")),
      state: fieldValue(form, "state").trim(),
      limit: parseInt(fieldValue(form, "limit"), 10) || 50,
      query: fieldValue(form, "query").trim(),
    };
    els.syncResult.textContent = "Syncing…";
    try {
      const result = await api("/api/sync", { method: "POST", body: payload });
      if (provider === "all") {
        const results = (result && result.results) || {};
        const errors = (result && result.errors) || {};
        const parts = [];
        Object.keys(results).forEach(function (id) {
          const stats = results[id] || {};
          parts.push(id + ": imported " + (stats.imported || 0) + ", updated " + (stats.updated || 0) + " of " + (stats.total || 0));
        });
        Object.keys(errors).forEach(function (id) {
          parts.push(id + ": " + errors[id]);
        });
        els.syncResult.textContent = parts.length ? parts.join("\n") : "No sync providers are enabled and available.";
      } else {
        els.syncResult.textContent =
          "Imported " + (result.imported || 0) + ", updated " + (result.updated || 0) + " of " + (result.total || 0) + " issues.";
      }
      toast("Sync complete", "success");
      await loadBoard();
    } catch (err) {
      els.syncResult.textContent = "Sync failed: " + err.message;
      toast("Sync failed: " + err.message, "error");
    }
  }


  function openHelpModal() {
    const root = clear(els.helpBody);

    const shortcuts = el("div", "help-section");
    shortcuts.appendChild(el("h3", null, "Shortcuts"));
    const shortcutList = el("ul", "help-list");
    [
      [["N"], "New card"],
      [["/"], "Focus search"],
      [["Ctrl", "Enter"], "Send comment from composer"],
      [["Esc"], "Close dialog, menu or panel"],
    ].forEach(function (row) {
      const li = el("li");
      row[0].forEach(function (key, idx) {
        if (idx > 0) li.appendChild(document.createTextNode("+"));
        li.appendChild(el("kbd", null, key));
      });
      li.appendChild(el("span", "desc", row[1]));
      shortcutList.appendChild(li);
    });
    shortcuts.appendChild(shortcutList);
    root.appendChild(shortcuts);

    if (state.config) {
      const info = el("div", "help-section");
      info.appendChild(el("h3", null, "Workspace"));
      const grid = el("dl", "info-grid");
      const rows = [
        ["Repo", (state.board && state.board.repo) || ""],
        ["Working dir", state.config.workdir || ""],
        ["Board file", state.config.board || ""],
        ["Base branch", state.config.base_branch || ""],
        ["Trigger column", state.config.trigger_column || ""],
      ];
      rows.forEach(function (row) {
        if (!row[1]) return;
        grid.appendChild(el("dt", null, row[0]));
        grid.appendChild(el("dd", null, row[1]));
      });
      if (grid.childElementCount) {
        info.appendChild(grid);
        root.appendChild(info);
      }
    }

    const flow = el("div", "help-section");
    flow.appendChild(el("h3", null, "Workflow"));
    const list = el("ul", "flow-list");
    columns().forEach(function (column) {
      const li = el("li");
      li.appendChild(el("span", "flow-name", column.name));
      const parts = [];
      const agent = columnAgent(column);
      if (agent) parts.push(agent.name);
      if (column.trigger) parts.push("auto-run");
      if (column.worktree) parts.push("worktree");
      if (column.merge) parts.push("auto-merge");
      if (column.on_success) parts.push("→ " + columnName(column.on_success));
      if (column.wip) parts.push("WIP " + column.wip);
      if (column.terminal) parts.push("terminal");
      if (parts.length) li.appendChild(el("span", "flow-meta", parts.join(" · ")));
      list.appendChild(li);
    });
    if (!list.childElementCount) list.appendChild(el("li", null, "No columns configured"));
    flow.appendChild(list);
    root.appendChild(flow);

    openModal(els.helpModal, ".icon");
  }


  function updateLocalCard(card) {
    if (!state.board || !Array.isArray(state.board.cards) || !card || !card.id) return;
    let found = false;
    for (let i = 0; i < state.board.cards.length; i += 1) {
      if (state.board.cards[i].id === card.id) {
        state.board.cards[i] = card;
        found = true;
        break;
      }
    }
    if (!found) state.board.cards.push(card);
  }

  function pruneLogBuffers(board) {
    if (!state.logBuffers.size) return;
    const list = board && Array.isArray(board.cards) ? board.cards : [];
    const active = {};
    for (let i = 0; i < list.length; i += 1) {
      const acts = Array.isArray(list[i].activity) ? list[i].activity : [];
      for (let j = 0; j < acts.length; j += 1) {
        const a = acts[j];
        if (a && a.kind === "run" && a.run_id && (a.status === "running" || a.status === "queued")) {
          active[a.run_id] = true;
        }
      }
    }
    Array.from(state.logBuffers.keys()).forEach(function (runId) {
      const buf = state.logBuffers.get(runId);
      if (!buf) return;
      const card = findCard(buf.cardId);
      if (!card) {
        state.logBuffers.delete(runId);
        return;
      }
      if (active[runId]) return;
      const acts = Array.isArray(card.activity) ? card.activity : [];
      const hasActivity = acts.some(function (a) { return a && a.run_id === runId; });
      if (hasActivity) {
        state.logBuffers.delete(runId);
      } else if (!(card.run && (card.run.status === "running" || card.run.status === "queued"))) {
        state.logBuffers.delete(runId);
      }
    });
  }

  function handleRunLog(data) {
    if (!data || typeof data !== "object") return;
    const cardId = String(data.card_id || "");
    const runId = String(data.run_id || "");
    const chunk = typeof data.chunk === "string" ? data.chunk : "";
    if (!cardId || !runId || !chunk) return;
    let buf = state.logBuffers.get(runId);
    if (!buf) {
      buf = { cardId: cardId, text: "" };
      state.logBuffers.set(runId, buf);
    } else {
      state.logBuffers.set(runId, buf);
    }
    buf.cardId = cardId;
    buf.text += chunk;
    if (buf.text.length > 400000) buf.text = buf.text.slice(-250000);
    if (state.selectedId === cardId && state.panel) {
      const pre = findStreamPre(runId);
      if (pre) {
        const nearBottom = pre.scrollTop + pre.clientHeight >= pre.scrollHeight - 24;
        if (pre.dataset.placeholder === "1") {
          pre.textContent = "";
          delete pre.dataset.placeholder;
          pre.classList.remove("placeholder");
        }
        pre.textContent += chunk;
        if (pre.textContent.length > 400000) pre.textContent = pre.textContent.slice(-250000);
        if (nearBottom) pre.scrollTop = pre.scrollHeight;
      } else {
        scheduleRender();
      }
    }
  }

  function connectSSE() {
    if (new URLSearchParams(window.location.search).has("noevents")) return;
    if (state.reconnectTimer) {
      window.clearTimeout(state.reconnectTimer);
      state.reconnectTimer = null;
    }
    if (state.sse) {
      state.sse.close();
      state.sse = null;
    }
    const suffix = token() ? "?token=" + encodeURIComponent(token()) : "";
    const source = new EventSource("/api/events" + suffix);
    state.sse = source;

    source.addEventListener("open", function () {
      state.sseFailures = 0;
      setServer(true, "connected");
      stopPolling();
    });
    source.addEventListener("board", function (event) {
      state.sseFailures = 0;
      setServer(true, "connected");
      try {
        const board = JSON.parse(event.data);
        if (!board || !Array.isArray(board.columns)) return;
        state.board = board;
        pruneLogBuffers(board);
        if (state.selectedId && !findCard(state.selectedId)) {
          closePanel();
        }
        scheduleRender();
        if (state.rawLogOpen && state.selectedId) refreshRawLog(true);
      } catch (err) {
      }
    });
    source.addEventListener("card", function (event) {
      try {
        const card = JSON.parse(event.data);
        if (!card || !card.id) return;
        updateLocalCard(card);
        scheduleRender();
      } catch (err) {
      }
    });
    source.addEventListener("run.log", function (event) {
      try {
        handleRunLog(JSON.parse(event.data));
      } catch (err) {
      }
    });
    source.addEventListener("error", function () {
      setServer(false, "reconnecting");
      state.sseFailures += 1;
      source.close();
      if (state.sse === source) state.sse = null;
      if (state.sseFailures >= 3) startPolling();
      const delay = Math.min(30000, 1000 * Math.pow(2, Math.min(state.sseFailures, 5)));
      state.reconnectTimer = window.setTimeout(connectSSE, delay);
    });
  }

  function startPolling() {
    if (state.pollTimer) return;
    state.pollTimer = window.setInterval(loadBoard, 10000);
  }

  function stopPolling() {
    if (state.pollTimer) {
      window.clearInterval(state.pollTimer);
      state.pollTimer = null;
    }
  }

  function isTyping(target) {
    if (!target) return false;
    const tag = target.tagName;
    return tag === "INPUT" || tag === "TEXTAREA" || tag === "SELECT" || target.isContentEditable;
  }


  function bindEvents() {
    els.menuBtn.addEventListener("click", toggleSidebar);
    els.sidebarClose.addEventListener("click", closeSidebar);
    els.sidebarBackdrop.addEventListener("click", closeSidebar);
    els.panelBackdrop.addEventListener("click", closePanel);
    els.search.addEventListener("input", function () {
      state.search = els.search.value.trim().toLowerCase();
      scheduleRender();
    });
    els.syncBtn.addEventListener("click", openSyncModal);
    els.addColumnBtn.addEventListener("click", function () { openColumnModal(null); });
    els.newBtn.addEventListener("click", function () { openCardModal(null); });
    els.manageAgentsBtn.addEventListener("click", function () { openAgentModal(null); });

    document.querySelectorAll("[data-theme-btn]").forEach(function (btn) {
      btn.addEventListener("click", toggleTheme);
    });

    document.addEventListener("click", function (event) {
      const viewBtn = event.target.closest("[data-view]");
      if (viewBtn) {
        setView(viewBtn.getAttribute("data-view"));
        return;
      }
      const helpTrigger = event.target.closest("[data-open-help]");
      if (helpTrigger) {
        openHelpModal();
        return;
      }
      const closer = event.target.closest("[data-close]");
      if (closer) {
        const id = closer.getAttribute("data-close");
        const modal = document.getElementById(id);
        if (modal) closeModal(modal);
        return;
      }
      allModals().forEach(function (modal) {
        if (modal && event.target === modal) closeModal(modal);
      });
    });

    document.addEventListener("keydown", function (event) {
      if (event.key === "Escape") {
        if (state.popover) {
          closePopover();
          event.preventDefault();
          return;
        }
        if (closeTopmostModal()) {
          event.preventDefault();
          return;
        }
        if (state.selectedId && matchesMedia(mqPanel)) {
          closePanel();
          event.preventDefault();
        }
        return;
      }
      if ((event.key === "n" || event.key === "N") && !isTyping(event.target) && !isModalOpen()) {
        event.preventDefault();
        openCardModal(null);
        return;
      }
      if (event.key === "/" && !isTyping(event.target) && !isModalOpen()) {
        event.preventDefault();
        els.search.focus();
      }
    });

    els.cardForm.addEventListener("submit", submitCardForm);
    els.cardDeleteBtn.addEventListener("click", function () {
      if (state.modal.cardEditId) deleteCard(state.modal.cardEditId);
    });

    els.columnForm.addEventListener("submit", submitColumnForm);
    els.columnDeleteBtn.addEventListener("click", showColumnDeleteConfirm);
    els.columnDeleteCancel.addEventListener("click", function () {
      els.columnDeleteConfirm.hidden = true;
    });
    els.columnDeleteConfirmBtn.addEventListener("click", deleteColumnConfirmed);
    els.columnMoveLeft.addEventListener("click", function () { moveColumnFromModal(-1); });
    els.columnMoveRight.addEventListener("click", function () { moveColumnFromModal(1); });

    els.agentNewBtn.addEventListener("click", function () {
      state.modal.agentEditId = null;
      refreshAgentModal();
      const nameInput = formField(els.agentForm, "name");
      if (nameInput) nameInput.focus();
    });
    els.agentForm.addEventListener("submit", submitAgentForm);
    els.agentDeleteBtn.addEventListener("click", deleteAgentFromModal);
    els.agentDefaultPrompt.addEventListener("click", function () {
      setFieldValue(els.agentForm, "prompt", DEFAULT_AGENT_PROMPT);
      const promptField = formField(els.agentForm, "prompt");
      if (promptField) promptField.focus();
    });

    els.syncProvider.addEventListener("change", updateSyncProviderPanel);
    els.syncForm.addEventListener("submit", submitSyncForm);

    if (mqSidebar) {
      const onSidebarChange = function () {
        if (!mqSidebar.matches) closeSidebar();
        syncResponsiveChrome();
      };
      if (mqSidebar.addEventListener) mqSidebar.addEventListener("change", onSidebarChange);
      else if (mqSidebar.addListener) mqSidebar.addListener(onSidebarChange);
    }
    if (mqPanel) {
      const onPanelChange = function () { syncResponsiveChrome(); };
      if (mqPanel.addEventListener) mqPanel.addEventListener("change", onPanelChange);
      else if (mqPanel.addListener) mqPanel.addListener(onPanelChange);
    }
  }

  async function boot() {
    bindEvents();
    await loadConfig();
    await loadBoard();
    const initialCard = query.get("card");
    if (initialCard && findCard(initialCard)) selectCard(initialCard);
    connectSSE();
  }

  boot();
})();
