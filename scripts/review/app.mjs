// No event handler here is a product approval operation.
export function reviewSession(view, now) {
  const { EffectiveNow, PlanExpiresAt, RegistrationExpiresAt } = view.Expiry;
  const budget = (Math.min(PlanExpiresAt, RegistrationExpiresAt) - EffectiveNow) * 1000;
  if (view.ApprovalEligible !== false || !Number.isSafeInteger(budget) || budget <= 0) {
    throw new Error("Unavailable review");
  }
  let status = "ready";
  let start;
  let last;
  return (event = "tick") => {
    if (status === "ready" && event === "start") {
      start = now();
      last = start;
      status = "pending";
    }
    let remaining = budget;
    if (status === "pending") {
      const current = now();
      remaining -= current - start;
      if (!Number.isFinite(remaining) || current < last || event === "expire" || remaining <= 0) {
        status = "expired";
      } else if (["approve", "decline", "cancel"].includes(event)) {
        status = event;
      }
      last = current;
    }
    return { status, remaining: status === "pending" || status === "ready" ? remaining : 0 };
  };
}

const outcomes = {
  approve: "Simulated approval",
  decline: "Simulated decline",
  cancel: "Review cancelled",
  expired: "Review expired",
};

function element(tag, text) {
  const node = document.createElement(tag);
  node.textContent = text;
  return node;
}

function byId(id) {
  return document.getElementById(id);
}

function field(label, value) {
  byId("facts").append(element("dt", label), element("dd", String(value)));
}

function showProjection(view) {
  const { Source, InlineJSON, RuntimeProfile, Limits } = view;
  byId("source").textContent = Source.EscapedExactContent;
  byId("filename").textContent = Source.Entrypoint;
  byId("sourceSize").textContent = `${Source.ByteLength} bytes · ${Source.FileCount} file`;
  byId("runtime").textContent = RuntimeProfile.Alias;
  byId("wall").textContent = `${Limits.WallTimeMS} ms · ${Limits.WallTimeOrigin}`;
  byId("input").textContent = `${InlineJSON.Slot} · ${InlineJSON.ByteLength} bytes`;
  byId("inputHash").textContent = InlineJSON.DigestHex;
  byId("output").textContent = `${Limits.OutputSlot} · ${Limits.OutputMaxJSONBytes} bytes max`;
  byId("locator").textContent = view.RegistrationIDHex;
  byId("digest").textContent = view.PlanDigestHex;
  byId("warnings").replaceChildren(...view.Warnings.map((text) => element("li", text)));
  byId("facts").replaceChildren();
  field("Registration sequence", view.RegistrationSequence);
  field("Installation", view.InstallationIDHex);
  field("Supervisor", view.SupervisorIDHex);
  field("Epoch", view.EpochSequence);
  field("Epoch digest", view.EpochDigestHex);
  field("Source profile", Source.Profile);
  field("Source media type", Source.MemberMediaType);
  field("Manifest media type", Source.ManifestMediaType);
  field("Source digest", Source.ContentDigestHex);
  field("Manifest digest", Source.ManifestDigestHex);
  field("Source policy", Source.ContentPolicy);
  field("Display encoding", Source.DisplayEncoding);
  field("Input policy", InlineJSON.ContentPolicy);
  field("Runtime bundle", RuntimeProfile.RuntimeBundleDigestHex);
  for (const [i, digest] of RuntimeProfile.ProfileReviewDigestHexes.entries()) {
    field(`Profile review ${i + 1}`, digest);
  }
  field("Profile registry", RuntimeProfile.ProfileRegistryDigestHex);
  field("Backend validation", RuntimeProfile.BackendValidationDigestHex);
  field("Backend configuration", RuntimeProfile.BackendConfigurationDigestHex);
  field("Trust snapshot", RuntimeProfile.TrustSnapshotDigestHex);
  field("Policy decision", RuntimeProfile.PolicyDecisionDigestHex);
  field("Fixture clock (Unix seconds)", view.Expiry.EffectiveNow);
  field("Plan expiry", view.Expiry.PlanExpiresAt);
  field("Registration expiry", view.Expiry.RegistrationExpiresAt);
  field("Ineligibility", view.ApprovalIneligibilityCode);
}

// Only a terminal practice approval selects evidence from the pinned report.
export function auditOutcome(view, status, report, damaged = false) {
  if (status !== "approve") return null;
  const matches = (v) =>
    v.RegistrationIDHex === view.RegistrationIDHex && v.PlanDigestHex === view.PlanDigestHex;
  if (matches(report.Views[1]))
    return {
      title: "Approval refused",
      description: "No attempt was created. There is no result or receipt.",
      steps: [
        "The public approval belongs to proposal 01.",
        "The Supervisor test rejected the different registration for proposal 02.",
      ],
    };
  if (!matches(report.Views[0])) throw new Error("Unknown registration");
  const receipt = report.Receipt;
  if (
    receipt.Registration !== view.RegistrationIDHex ||
    receipt.Plan !== view.PlanDigestHex ||
    receipt.Manifest !== view.Source.ManifestDigestHex
  )
    throw new Error("Mismatched receipt");
  const steps = [
    "One approval was consumed. After two lost replies the same attempt was recovered.",
    "Early completion was refused. Recovery resumed after lost replies for lifecycle creation and the first fake operation.",
    `Each simulated operation applied once: ${report.Operations.join(" → ")}.`,
    "Cleanup was confirmed. The synthetic result was committed last. A lost reply blocked reads until recovery.",
  ];
  if (damaged)
    return {
      title: "Recovery failed",
      description:
        "The copy failed validation. The result and receipt preview are withheld. Return to the original record to compare.",
      steps: [
        ...steps,
        "The test changed the stored result in a separate copy. Reopening failed before a reader was available.",
      ],
    };
  return {
    title: "Simulated completion",
    description:
      "The original record reopened successfully. The test recovered one completion without repeating any operation.",
    steps: [
      ...steps,
      "An identical retry returned the same digest. A changed result was refused.",
      "Restoring the damaged copy from the original bytes reproduced the same completion.",
    ],
    receipt,
  };
}

function showWalkthrough(view, status, report, damaged) {
  const outcome = auditOutcome(view, status, report, damaged);
  const r = outcome?.receipt;
  byId("trace").hidden = !outcome;
  byId("inspect").hidden = !outcome;
  byId("copies").hidden = !outcome || view !== report.Views[0];
  byId("original").setAttribute("aria-pressed", String(!damaged));
  byId("damaged").setAttribute("aria-pressed", String(damaged));
  byId("auditLabel").textContent =
    view === report.Views[0] ? "Proposal 01 · Recovery tests" : "Proposal 02 · Binding test";
  byId("traceTitle").textContent = outcome?.title ?? "";
  byId("disposition").textContent = outcome?.description ?? "";
  byId("steps").replaceChildren(...(outcome?.steps ?? []).map((text) => element("li", text)));
  byId("evidence").hidden = !r;
  byId("result").textContent = r?.Result ?? "";
  byId("size").textContent = r
    ? `${r.Bytes} bytes · Fixed JSON fixture · SHA-256 checked at build time`
    : "";
  const bindings = byId("bindings");
  bindings.replaceChildren();
  if (!r) return;
  for (const [key, value] of [
    ["Registration ID", r.Registration],
    ["Plan digest", r.Plan],
    ["Source manifest digest", r.Manifest],
    ["Attempt ID", report.Attempt],
    ["Commit sequence", r.Sequence],
    ["Result digest", r.ResultDigest],
    ["Unsigned transcript digest", r.TranscriptDigest],
    ["Completion digest", report.Completion],
  ])
    bindings.append(element("dt", key), element("dd", String(value)));
}

export function mount(views, report) {
  const choices = [...document.querySelectorAll("#choices button")];
  const sessions = views.map((view) => reviewSession(view, Date.now));
  let selected = 0;
  let damaged = false;
  let timer;
  let stopped = false;
  const observer = new MutationObserver(disable);

  function disable() {
    stopped = true;
    observer.disconnect();
    clearInterval(timer);
    byId("workspace").hidden = true;
    byId("failure").hidden = false;
    byId("failure").focus();
  }

  function update(event, focus = false) {
    if (stopped) return;
    if (observer.takeRecords().length) return disable();
    const { status, remaining } = sessions[selected](event);
    const pending = status === "pending";
    const ready = status === "ready";
    if (!pending) clearInterval(timer);
    byId("start").hidden = !ready;
    byId("actions").hidden = !pending;
    byId("clock").hidden = !pending;
    byId("clock").textContent = `${Math.ceil(remaining / 1000)} s remaining`;
    const message = ready ? "Ready to review" : pending ? "Review in progress" : outcomes[status];
    const heading = byId("status");
    if (heading.textContent !== message) heading.textContent = message;
    if (report && !pending) showWalkthrough(views[selected], status, report, damaged);
    byId("final").hidden = ready || pending;
    if (
      focus ||
      (status === "expired" && document.hasFocus() && document.activeElement === document.body)
    )
      (pending ? byId("cancel") : heading).focus();
  }

  function select(index) {
    if (stopped) return;
    if (observer.takeRecords().length) return disable();
    sessions[selected]("cancel");
    clearInterval(timer);
    selected = index;
    damaged = false;
    observer.disconnect();
    showProjection(views[index]);
    byId("caseLabel").textContent = `Practice decision · Proposal 0${index + 1}`;
    for (const [i, button] of choices.entries())
      button.setAttribute("aria-pressed", String(i === index));
    observer.observe(byId("projection"), { childList: true, characterData: true, subtree: true });
    update("tick");
  }

  for (const [i, button] of choices.entries()) {
    button.addEventListener("click", () => {
      if (selected !== i) select(i);
    });
  }
  if (report) {
    byId("inspect").addEventListener("click", () => {
      if (stopped || byId("trace").hidden) return;
      byId("traceTitle").focus();
      byId("trace").scrollIntoView();
    });
    for (const choice of ["original", "damaged"]) {
      byId(choice).addEventListener("click", () => {
        if (stopped || byId("copies").hidden) return;
        damaged = choice === "damaged";
        update("tick");
      });
    }
  }
  byId("start").addEventListener("click", () => {
    if (!document.hasFocus() || document.hidden || stopped) return;
    timer = setInterval(() => update("tick"), 500);
    update("start", true);
  });
  for (const action of ["approve", "decline", "cancel", "expire"]) {
    byId(action).addEventListener("click", () => {
      update(document.hidden || !document.hasFocus() ? "cancel" : action, true);
    });
  }
  const invalidate = () => update("cancel");
  window.addEventListener("blur", invalidate);
  window.addEventListener("pagehide", invalidate);
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) invalidate();
  });
  document.addEventListener("keydown", (event) => {
    if (event.key === "Escape" && !byId("actions").hidden) update("cancel", true);
  });
  select(0);
  byId("workspace").hidden = false;
  byId("failure").hidden = true;
}
