const vpnFinder = $("egressVPNFinder");
const vpnFind = $("egressFindVPN");
const vpnFinderStatus = $("egressFinderStatus");
const vpnChoiceRow = $("egressVPNChoiceRow");
const vpnChoiceSelect = $("egressVPNChoice");
const vpnUse = $("egressUseVPN");
let vpnChoices = [];
let vpnFinderKey = "";
let vpnFinderBusy = false;

$("egressManualVPN").textContent = ownerEgressText.manual;
$("egressFinderHint").textContent = ownerEgressText.find_hint;
vpnFind.textContent = ownerEgressText.find;
vpnUse.textContent = ownerEgressText.use;

function updateVPNFinderButtons() {
  vpnFind.disabled = vpnFinderBusy || egressBusy || !vpnFinderKey;
  vpnChoiceSelect.disabled = vpnFind.disabled || !vpnChoices.length;
  vpnUse.disabled = vpnChoiceSelect.disabled || vpnChoiceSelect.value === "";
}

function setVPNChoices(choices) {
  vpnChoices = choices;
  const options = choices.map((choice, index) => {
    const label = choice.label && choice.label !== choice.interface
      ? choice.label + " (" + choice.interface + ")"
      : choice.interface;
    return new Option(label, String(index));
  });
  if (choices.length > 1) options.unshift(new Option(ownerEgressText.find_choose, ""));
  vpnChoiceSelect.replaceChildren(...options);
  vpnChoiceSelect.hidden = choices.length < 2;
  vpnChoiceRow.hidden = !choices.length;
  updateVPNFinderButtons();
}

function syncVPNFinder() {
  const key = !vpnFinder.hidden && checkRoute && checkHost.value
    ? JSON.stringify([checkRoute, checkHost.value]) : "";
  if (vpnFinderKey !== key) {
    vpnFinderKey = key;
    vpnFinderStatus.textContent = "";
    setVPNChoices([]);
  }
  updateVPNFinderButtons();
}

window.renderVPNFinder = function (state) {
  vpnFinder.hidden = !state?.vpn_configurable;
  syncVPNFinder();
};

checkHost.addEventListener("change", syncVPNFinder);
vpnChoiceSelect.addEventListener("change", updateVPNFinderButtons);

// GPT: Show confirmed VPN choices without changing the saved route.
vpnFind.addEventListener("click", async () => {
  if (vpnFind.disabled) return;
  const key = vpnFinderKey;
  vpnFinderBusy = true;
  setVPNChoices([]);
  vpnFinderStatus.textContent = ownerEgressText.find_running;
  try {
    const result = await post("/api/egress/vpn/find", { host: checkHost.value });
    if (key !== vpnFinderKey) return;
    const options = result?.choices || [];
    setVPNChoices(options);
    const status = options.length > 1 ? "many" : result?.status;
    vpnFinderStatus.textContent = ownerEgressText["find_" + status] || ownerEgressText["check_" + status] || "";
  } finally {
    vpnFinderBusy = false;
    updateVPNFinderButtons();
  }
});

// GPT: Save the owner's confirmed VPN choice through the normal route settings path.
vpnUse.addEventListener("click", async () => {
  const choice = vpnChoices[Number(vpnChoiceSelect.value)];
  if (vpnUse.disabled || !choice || egressBusy) return;
  vpnFinderBusy = true;
  updateVPNFinderButtons();
  try {
    const saved = await saveOwnerEgress({
      mode: "vpn",
      vpn: { interface: choice.interface, dns: choice.dns },
    });
    if (saved) {
      setVPNChoices([]);
      vpnFinderStatus.textContent = ownerEgressText.find_applied;
    }
  } finally {
    vpnFinderBusy = false;
    updateVPNFinderButtons();
  }
});
