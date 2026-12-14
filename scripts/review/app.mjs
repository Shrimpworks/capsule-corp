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

export function mount(views) {
  const choices = [...document.querySelectorAll("#choices button")];
  const sessions = views.map((view) => reviewSession(view, Date.now));
  let selected = 0;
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
