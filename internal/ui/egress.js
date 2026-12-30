const ownerEgressText = {
  "manual": "\u0420\u0443\u0447\u043d\u044b\u0435 \u043d\u0430\u0441\u0442\u0440\u043e\u0439\u043a\u0438 VPN",
  "find": "\u041d\u0430\u0439\u0442\u0438 \u043c\u043e\u0439 VPN",
  "use": "\u0418\u0441\u043f\u043e\u043b\u044c\u0437\u043e\u0432\u0430\u0442\u044c",
  "find_hint": "\u0412\u043a\u043b\u044e\u0447\u0438\u0442\u0435 VPN \u0438 \u0432\u044b\u0431\u0435\u0440\u0438\u0442\u0435 \u0440\u0430\u0437\u0440\u0435\u0448\u0451\u043d\u043d\u044b\u0439 \u0441\u0430\u0439\u0442 \u0434\u043b\u044f \u043f\u0440\u043e\u0432\u0435\u0440\u043a\u0438.",
  "find_running": "\u0418\u0449\u0435\u043c VPN \u0438 \u043f\u0440\u043e\u0432\u0435\u0440\u044f\u0435\u043c \u0441\u0430\u0439\u0442\u2026",
  "find_found": "\u0421\u0430\u0439\u0442 \u0434\u043e\u0441\u0442\u0443\u043f\u0435\u043d \u0447\u0435\u0440\u0435\u0437 VPN.",
  "find_choose": "\u0412\u044b\u0431\u0435\u0440\u0438\u0442\u0435 VPN",
  "find_many": "\u0421\u0430\u0439\u0442 \u0434\u043e\u0441\u0442\u0443\u043f\u0435\u043d \u0447\u0435\u0440\u0435\u0437 \u043d\u0435\u0441\u043a\u043e\u043b\u044c\u043a\u043e VPN. \u0412\u044b\u0431\u0435\u0440\u0438\u0442\u0435 \u043d\u0443\u0436\u043d\u044b\u0439. \u0415\u0441\u043b\u0438 \u0441\u043e\u043c\u043d\u0435\u0432\u0430\u0435\u0442\u0435\u0441\u044c, \u043e\u0441\u0442\u0430\u0432\u044c\u0442\u0435 \u0432\u043a\u043b\u044e\u0447\u0451\u043d\u043d\u044b\u043c \u043e\u0434\u0438\u043d VPN \u0438 \u043f\u043e\u0432\u0442\u043e\u0440\u0438\u0442\u0435 \u043f\u043e\u0438\u0441\u043a.",
  "find_no_interfaces": "\u0410\u043a\u0442\u0438\u0432\u043d\u044b\u0439 VPN-\u0438\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441 \u043d\u0435 \u043d\u0430\u0439\u0434\u0435\u043d. \u0412\u043a\u043b\u044e\u0447\u0438\u0442\u0435 VPN \u0438 \u043f\u043e\u0432\u0442\u043e\u0440\u0438\u0442\u0435 \u043f\u043e\u0438\u0441\u043a.",
  "find_no_dns": "\u0421\u0438\u0441\u0442\u0435\u043c\u0430 \u043d\u0435 \u0441\u043e\u043e\u0431\u0449\u0438\u043b\u0430 \u0430\u0434\u0440\u0435\u0441 DNS \u0434\u043b\u044f \u0430\u043a\u0442\u0438\u0432\u043d\u043e\u0433\u043e VPN. \u0415\u0433\u043e \u043c\u043e\u0436\u043d\u043e \u0443\u043a\u0430\u0437\u0430\u0442\u044c \u0432 \u0440\u0443\u0447\u043d\u044b\u0445 \u043d\u0430\u0441\u0442\u0440\u043e\u0439\u043a\u0430\u0445.",
  "find_no_route": "\u041d\u0438 \u043e\u0434\u0438\u043d \u043d\u0430\u0439\u0434\u0435\u043d\u043d\u044b\u0439 VPN \u043d\u0435 \u043f\u0440\u043e\u0448\u0451\u043b \u043f\u0440\u043e\u0432\u0435\u0440\u043a\u0443 DNS \u0438 HTTPS \u0434\u043b\u044f \u044d\u0442\u043e\u0433\u043e \u0441\u0430\u0439\u0442\u0430.",
  "find_unavailable": "\u041d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u043f\u043e\u043b\u0443\u0447\u0438\u0442\u044c \u0441\u0432\u0435\u0434\u0435\u043d\u0438\u044f \u043e VPN-\u0438\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441\u0430\u0445.",
  "find_timeout": "\u041f\u043e\u0438\u0441\u043a \u0437\u0430\u043d\u044f\u043b \u0441\u043b\u0438\u0448\u043a\u043e\u043c \u043c\u043d\u043e\u0433\u043e \u0432\u0440\u0435\u043c\u0435\u043d\u0438. \u041f\u043e\u0432\u0442\u043e\u0440\u0438\u0442\u0435 \u043f\u043e\u043f\u044b\u0442\u043a\u0443.",
  "find_applied": "\u0420\u0435\u0436\u0438\u043c \u00ab\u0422\u043e\u043b\u044c\u043a\u043e \u0447\u0435\u0440\u0435\u0437 VPN\u00bb \u0432\u043a\u043b\u044e\u0447\u0451\u043d.",
  "check_button": "\u041f\u0440\u043e\u0432\u0435\u0440\u0438\u0442\u044c \u043c\u0430\u0440\u0448\u0440\u0443\u0442",
  "check_label": "\u0420\u0430\u0437\u0440\u0435\u0448\u0451\u043d\u043d\u044b\u0439 \u0441\u0430\u0439\u0442",
  "check_empty": "\u0414\u043e\u0431\u0430\u0432\u044c\u0442\u0435 \u0434\u043e\u043c\u0435\u043d \u0432 \u0441\u043f\u0438\u0441\u043e\u043a \u0440\u0430\u0437\u0440\u0435\u0448\u0451\u043d\u043d\u044b\u0445 \u0441\u0430\u0439\u0442\u043e\u0432.",
  "check_running": "\u041f\u0440\u043e\u0432\u0435\u0440\u044f\u0435\u043c DNS \u0438 \u0441\u043e\u0435\u0434\u0438\u043d\u0435\u043d\u0438\u0435 HTTPS\u2026",
  "check_dns": "DNS",
  "check_dns_ok": "\u0438\u043c\u044f \u0440\u0430\u0437\u0440\u0435\u0448\u0435\u043d\u043e, \u043c\u0430\u0440\u0448\u0440\u0443\u0442 \u043a DNS",
  "check_dns_system": "\u0438\u043c\u044f \u0440\u0430\u0437\u0440\u0435\u0448\u0435\u043d\u043e \u0441\u0438\u0441\u0442\u0435\u043c\u043d\u044b\u043c \u0440\u0435\u0437\u043e\u043b\u0432\u0435\u0440\u043e\u043c",
  "check_dns_blocked": "\u043c\u0430\u0440\u0448\u0440\u0443\u0442 \u043a DNS \u0447\u0435\u0440\u0435\u0437 \u0432\u044b\u0431\u0440\u0430\u043d\u043d\u044b\u0439 VPN \u043d\u0435 \u043f\u043e\u0434\u0442\u0432\u0435\u0440\u0436\u0434\u0451\u043d",
  "check_dns_failed": "\u043d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u0440\u0430\u0437\u0440\u0435\u0448\u0438\u0442\u044c \u0438\u043c\u044f",
  "check_address_denied": "\u0430\u0434\u0440\u0435\u0441 \u0441\u0430\u0439\u0442\u0430 \u0437\u0430\u043f\u0440\u0435\u0449\u0451\u043d \u043f\u0440\u0430\u0432\u0438\u043b\u0430\u043c\u0438 \u0443\u0437\u043b\u0430",
  "check_connected": "HTTPS-\u0441\u043e\u0435\u0434\u0438\u043d\u0435\u043d\u0438\u0435 \u043f\u043e\u0434\u0442\u0432\u0435\u0440\u0436\u0434\u0435\u043d\u043e",
  "check_blocked": "\u043f\u043e\u0434\u043a\u043b\u044e\u0447\u0435\u043d\u0438\u0435 \u043a \u0441\u0430\u0439\u0442\u0443 \u0437\u0430\u0431\u043b\u043e\u043a\u0438\u0440\u043e\u0432\u0430\u043d\u043e \u0432\u044b\u0431\u0440\u0430\u043d\u043d\u044b\u043c \u0440\u0435\u0436\u0438\u043c\u043e\u043c",
  "check_failed": "\u043d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u043e\u0442\u043a\u0440\u044b\u0442\u044c TCP-\u0441\u043e\u0435\u0434\u0438\u043d\u0435\u043d\u0438\u0435",
  "check_tls_failed": "\u043d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u0443\u0441\u0442\u0430\u043d\u043e\u0432\u0438\u0442\u044c HTTPS \u0438\u043b\u0438 \u043f\u043e\u0434\u0442\u0432\u0435\u0440\u0434\u0438\u0442\u044c \u0441\u0435\u0440\u0442\u0438\u0444\u0438\u043a\u0430\u0442",
  "check_port_denied": "\u043f\u043e\u0440\u0442 HTTPS (443) \u0437\u0430\u043f\u0440\u0435\u0449\u0451\u043d \u043d\u0430\u0441\u0442\u0440\u043e\u0439\u043a\u0430\u043c\u0438 \u0443\u0437\u043b\u0430",
  "check_host_denied": "\u0441\u0430\u0439\u0442 \u043e\u0442\u0441\u0443\u0442\u0441\u0442\u0432\u0443\u0435\u0442 \u0432 \u0441\u043f\u0438\u0441\u043a\u0435 \u0440\u0430\u0437\u0440\u0435\u0448\u0451\u043d\u043d\u044b\u0445",
  "check_busy": "\u0434\u0440\u0443\u0433\u0430\u044f \u043f\u0440\u043e\u0432\u0435\u0440\u043a\u0430 \u0443\u0436\u0435 \u0432\u044b\u043f\u043e\u043b\u043d\u044f\u0435\u0442\u0441\u044f",
  "check_canceled": "\u043f\u0440\u043e\u0432\u0435\u0440\u043a\u0430 \u043e\u0442\u043c\u0435\u043d\u0435\u043d\u0430",
  "check_mode": "\u0421\u043e\u0445\u0440\u0430\u043d\u0451\u043d\u043d\u044b\u0439 \u043c\u0430\u0440\u0448\u0440\u0443\u0442",
  "vpn_label": "VPN-\u0438\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441",
  "vpn_dns": "IP-\u0430\u0434\u0440\u0435\u0441 DNS-\u0441\u0435\u0440\u0432\u0435\u0440\u0430 VPN",
  "vpn_pick": "\u0412\u044b\u0431\u0435\u0440\u0438\u0442\u0435 \u0438\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441",
  "vpn_refresh": "\u041e\u0431\u043d\u043e\u0432\u0438\u0442\u044c \u0441\u043f\u0438\u0441\u043e\u043a",
  "vpn_empty": "\u041f\u043e\u0434\u043a\u043b\u044e\u0447\u0438\u0442\u0435 VPN \u0438 \u043e\u0431\u043d\u043e\u0432\u0438\u0442\u0435 \u0441\u043f\u0438\u0441\u043e\u043a. \u041f\u043e\u0434\u0434\u0435\u0440\u0436\u0438\u0432\u0430\u044e\u0442\u0441\u044f TUN \u0438 WireGuard.",
  "vpn_list_error": "\u041d\u0435 \u0443\u0434\u0430\u043b\u043e\u0441\u044c \u0437\u0430\u0433\u0440\u0443\u0437\u0438\u0442\u044c \u0441\u043f\u0438\u0441\u043e\u043a VPN-\u0438\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441\u043e\u0432. \u041f\u043e\u0432\u0442\u043e\u0440\u0438\u0442\u0435 \u043e\u0431\u043d\u043e\u0432\u043b\u0435\u043d\u0438\u0435.",
  "vpn_saved": "\u041d\u0430\u0441\u0442\u0440\u043e\u0439\u043a\u0438 \u043c\u0430\u0440\u0448\u0440\u0443\u0442\u0430 \u0441\u043e\u0445\u0440\u0430\u043d\u0435\u043d\u044b.",
  "vpn_unconfigured": "\u0414\u043b\u044f \u044d\u0442\u043e\u0433\u043e \u0443\u0437\u043b\u0430 \u0441\u0442\u0440\u043e\u0433\u0438\u0439 \u0440\u0435\u0436\u0438\u043c VPN \u0435\u0449\u0451 \u043d\u0435 \u043d\u0430\u0441\u0442\u0440\u043e\u0435\u043d.",
  "heading": "\u0418\u0441\u0445\u043e\u0434\u044f\u0449\u0438\u0439 \u043c\u0430\u0440\u0448\u0440\u0443\u0442",
  "system": "\u041f\u043e \u043c\u0430\u0440\u0448\u0440\u0443\u0442\u0443 \u043a\u043e\u043c\u043f\u044c\u044e\u0442\u0435\u0440\u0430",
  "direct": "\u0422\u043e\u043b\u044c\u043a\u043e \u043f\u0440\u044f\u043c\u043e\u0439 \u0432\u044b\u0445\u043e\u0434",
  "vpn": "\u0422\u043e\u043b\u044c\u043a\u043e \u0447\u0435\u0440\u0435\u0437 VPN",
  "physical": "\u0424\u0438\u0437\u0438\u0447\u0435\u0441\u043a\u0438\u0439 \u0438\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441",
  "tunnel": "\u0422\u0443\u043d\u043d\u0435\u043b\u044c / VPN",
  "unknown": "\u0418\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441 \u043d\u0435 \u043e\u043f\u0440\u0435\u0434\u0435\u043b\u0451\u043d",
  "connected": "\u0421\u043e\u0435\u0434\u0438\u043d\u0435\u043d\u0438\u0435 \u043e\u0442\u043a\u0440\u044b\u0442\u043e",
  "blocked": "\u0417\u0430\u0431\u043b\u043e\u043a\u0438\u0440\u043e\u0432\u0430\u043d\u043e \u0440\u0435\u0436\u0438\u043c\u043e\u043c \u0432\u044b\u0445\u043e\u0434\u0430",
  "failed": "\u041e\u0448\u0438\u0431\u043a\u0430 \u0441\u043e\u0435\u0434\u0438\u043d\u0435\u043d\u0438\u044f",
  "pending": "\u041d\u043e\u0432\u044b\u0445 \u0441\u043e\u0435\u0434\u0438\u043d\u0435\u043d\u0438\u0439 \u043f\u043e\u043a\u0430 \u043d\u0435\u0442.",
  "apply": "\u041f\u0440\u0438\u043c\u0435\u043d\u0438\u0442\u044c",
  "vpn_note": "\u0417\u0430\u043f\u0440\u043e\u0441\u044b \u043f\u043e\u0439\u0434\u0443\u0442 \u0442\u043e\u043b\u044c\u043a\u043e \u043d\u0430 VPN-\u0438\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441. \u0415\u0441\u043b\u0438 \u043e\u043d \u043d\u0435\u0434\u043e\u0441\u0442\u0443\u043f\u0435\u043d \u0438\u043b\u0438 VPN \u0438\u0441\u043a\u043b\u044e\u0447\u0430\u0435\u0442 \u0430\u0434\u0440\u0435\u0441, \u0437\u0430\u043f\u0440\u043e\u0441 \u0431\u043b\u043e\u043a\u0438\u0440\u0443\u0435\u0442\u0441\u044f.",
  "offline": "\u041f\u0430\u043d\u0435\u043b\u044c \u0443\u0437\u043b\u0430 \u043d\u0435\u0434\u043e\u0441\u0442\u0443\u043f\u043d\u0430.",
  "note": "\u0418\u0437\u043c\u0435\u043d\u0435\u043d\u0438\u0435 \u043c\u0430\u0440\u0448\u0440\u0443\u0442\u0430 \u0438\u043b\u0438 \u043f\u0430\u0440\u0430\u043c\u0435\u0442\u0440\u043e\u0432 VPN \u0437\u0430\u0432\u0435\u0440\u0448\u0438\u0442 \u0442\u0435\u043a\u0443\u0449\u0438\u0435 \u0441\u043e\u0435\u0434\u0438\u043d\u0435\u043d\u0438\u044f.",
  "unavailable": "\u041f\u0440\u043e\u0432\u0435\u0440\u043a\u0430 \u0438 \u043f\u0440\u0438\u0432\u044f\u0437\u043a\u0430 \u0444\u0438\u0437\u0438\u0447\u0435\u0441\u043a\u043e\u0433\u043e \u0438\u043d\u0442\u0435\u0440\u0444\u0435\u0439\u0441\u0430 \u0434\u043e\u0441\u0442\u0443\u043f\u043d\u044b \u043d\u0430 Windows."
};
let ownerMode = "";
let ownerVPN = null;
let vpnInterfaces = [];
let vpnSupported = false;
let egressBusy = false;
const egressSelect = $("egressMode");
const egressApply = $("egressApply");
const vpnFields = $("egressVPNFields");
const vpnSelect = $("egressVPNInterface");
const vpnDNS = $("egressVPNDNS");
const vpnRefresh = $("egressVPNRefresh");
const egressStatus = $("egressSaveStatus");
const checkHost = $("egressCheckHost");
const checkButton = $("egressCheck");
const checkResult = $("egressCheckResult");
let checkHosts = "";
let checkRoute = "";
let checkBusy = false;

$("egressTitle").textContent = ownerEgressText.heading;
egressSelect.options[0].textContent = ownerEgressText.system;
egressSelect.options[1].textContent = ownerEgressText.direct;
egressSelect.options[2].textContent = ownerEgressText.vpn;
egressApply.textContent = ownerEgressText.apply;
$("egressVPNLabel").textContent = ownerEgressText.vpn_label;
$("egressVPNDNSLabel").textContent = ownerEgressText.vpn_dns;
vpnRefresh.textContent = ownerEgressText.vpn_refresh;
$("egressCheckLabel").textContent = ownerEgressText.check_label;
checkButton.textContent = ownerEgressText.check_button;

// GPT: Let the owner choose strict VPN and save the interface and DNS in one action.
function updateEgressButton() {
  const linuxVPN = !vpnFields.hidden;
  const hasInterface = Boolean(vpnSelect.value);
  const hasDNS = Boolean(vpnDNS.value.trim());
  const vpnReady = linuxVPN ? hasInterface && hasDNS : vpnSupported;
  egressSelect.options[2].disabled = !vpnReady && egressSelect.value !== "vpn";
  if (ownerMode) {
    $("egressNote").textContent = [
      ownerEgressText.note,
      egressSelect.value === "vpn" ? ownerEgressText.vpn_note : "",
      vpnReady ? "" : ownerEgressText.vpn_unconfigured,
    ].filter(Boolean).join(" ");
  }
  egressApply.disabled = egressBusy || !ownerMode
    || (egressSelect.value === "vpn" && !vpnReady)
    || (linuxVPN && hasInterface !== hasDNS)
    || (ownerMode === egressSelect.value && (!linuxVPN || !hasInterface && !ownerVPN?.interface));
  egressSelect.disabled = egressBusy || !ownerMode;
  vpnSelect.disabled = vpnDNS.disabled = egressSelect.disabled;
}

function renderVPNInterfaces(selected) {
  const names = new Set(vpnInterfaces);
  if (ownerVPN?.interface) names.add(ownerVPN.interface);
  if (selected) names.add(selected);
  vpnSelect.replaceChildren(new Option(ownerEgressText.vpn_pick, ""));
  for (const name of names) vpnSelect.add(new Option(name, name));
  vpnSelect.value = selected;
}

// GPT: Refresh on demand without overwriting unsaved selections.
async function loadVPNInterfaces() {
  vpnRefresh.disabled = true;
  const status = $("egressVPNListStatus");
  try {
    const response = await fetch("/api/egress/vpn", { cache: "no-store" });
    if (!response.ok) throw Error(response.status);
    vpnInterfaces = await response.json();
    renderVPNInterfaces(vpnSelect.value);
    status.textContent = vpnInterfaces.length ? "" : ownerEgressText.vpn_empty;
  } catch {
    status.textContent = ownerEgressText.vpn_list_error;
  } finally {
    vpnRefresh.disabled = false;
  }
}

// GPT: Keep the diagnostic result tied to the saved route and site that were tested.
function renderRouteCheck(state) {
  const hosts = state?.egress_check_hosts || [];
  const route = state?.egress_mode ? JSON.stringify([state.egress_mode, state.vpn_interface, state.vpn_dns]) : "";
  if (checkRoute !== route) {
    checkRoute = route;
    checkResult.textContent = "";
  }
  if (checkHosts !== hosts.join("\n")) {
    const previous = checkHost.value;
    checkHosts = hosts.join("\n");
    checkHost.replaceChildren(...hosts.map(host => new Option(host, host)));
    if (hosts.includes(previous)) {
      checkHost.value = previous;
    } else {
      checkResult.textContent = "";
    }
  }
  checkHost.disabled = checkButton.disabled = checkBusy || !checkHost.value || !route;
  $("egressCheckHint").textContent = route && !hosts.length ? ownerEgressText.check_empty : "";
}

function describeRouteCheck(result) {
  const text = ownerEgressText;
  const dns = {
    ok: result.dns_interface ? text.check_dns_ok : text.check_dns_system,
    failed: text.check_dns_failed,
    vpn_blocked: text.check_dns_blocked,
    address_denied: text.check_address_denied,
  }[result.dns_status];
  const status = result.dns_status && result.dns_status !== "ok" ? "" : text["check_" + result.status];
  return [
    result.host,
    text.check_mode + " — " + (text[result.mode] || text.unknown),
    dns && [text.check_dns + " — " + dns, result.dns_interface].filter(Boolean).join(" · "),
    status && [status, result.interface && [text[result.kind] || text.unknown, result.interface].join(" · ")].filter(Boolean).join(" · "),
  ].filter(Boolean).join(" | ");
}

checkHost.addEventListener("change", () => { checkResult.textContent = ""; });
checkButton.addEventListener("click", async () => {
  if (checkButton.disabled) return;
  const host = checkHost.value;
  const route = checkRoute;
  checkBusy = true;
  checkHost.disabled = checkButton.disabled = true;
  checkResult.textContent = ownerEgressText.check_running;
  try {
    const result = await post("/api/egress/check", { host });
    if (checkRoute === route && checkHost.value === host) {
      checkResult.textContent = result ? describeRouteCheck(result) : "";
    }
  } finally {
    checkBusy = false;
    checkHost.disabled = checkButton.disabled = !checkHost.value || !checkRoute;
  }
});

window.renderOwnerEgress = function (state) {
  renderRouteCheck(state);
  window.renderVPNFinder?.(state);
  const row = $("egressOverview");
  const card = $("egressSettings");
  if (!state?.egress_mode) {
    if (!card.hidden) $("egressLast").textContent = ownerEgressText.offline;
    ownerMode = "";
    updateEgressButton();
    row.hidden = true;
    return;
  }
  card.hidden = false;
  row.hidden = false;
  if (ownerMode !== state.egress_mode) {
    ownerMode = state.egress_mode;
    egressSelect.value = ownerMode;
  }
  vpnSupported = state.egress_supported;
  egressSelect.options[1].disabled = !(state.egress_direct_supported ?? vpnSupported);
  const firstShow = vpnFields.hidden && state.vpn_configurable;
  vpnFields.hidden = !state.vpn_configurable;
  if (!vpnFields.hidden) {
    const saved = { interface: state.vpn_interface || "", dns: state.vpn_dns || "" };
    if (saved.interface !== ownerVPN?.interface || saved.dns !== ownerVPN?.dns) {
      ownerVPN = saved;
      renderVPNInterfaces(saved.interface);
      vpnDNS.value = saved.dns;
    }
    if (firstShow) loadVPNInterfaces();
  }
  updateEgressButton();

  const last = state.last_egress;
  const detail = last
    ? [last.host, ownerEgressText[last.kind] || ownerEgressText.unknown, last.interface,
       ownerEgressText[last.outcome], new Date(last.checked_at).toLocaleTimeString()].filter(Boolean).join(" · ")
    : ownerEgressText.pending;
  $("egressLast").textContent = detail;
  row.textContent = [ownerEgressText[ownerMode] || ownerEgressText.unknown, detail].join(" · ");
};

function editEgressSettings() {
  egressStatus.textContent = "";
  updateEgressButton();
}

egressSelect.addEventListener("change", editEgressSettings);
vpnSelect.addEventListener("change", editEgressSettings);
vpnDNS.addEventListener("input", editEgressSettings);
vpnRefresh.addEventListener("click", loadVPNInterfaces);
egressApply.addEventListener("click", async () => {
  if (egressApply.disabled) return;
  const settings = { mode: egressSelect.value };
  if (!vpnFields.hidden) {
    settings.vpn = { interface: vpnSelect.value, dns: vpnDNS.value.trim() };
  }
  await saveOwnerEgress(settings);
});

// GPT: Use one save flow for manual settings and a confirmed VPN search result.
async function saveOwnerEgress(settings) {
  if (egressBusy) return false;
  egressBusy = true;
  egressStatus.textContent = "";
  updateEgressButton();
  window.updateVPNFinderButtons?.();
  try {
    const result = await post("/api/egress", settings);
    if (!result?.ok) return false;
    await poll();
    egressStatus.textContent = ownerEgressText.vpn_saved;
    return true;
  } finally {
    egressBusy = false;
    updateEgressButton();
    window.updateVPNFinderButtons?.();
  }
}
