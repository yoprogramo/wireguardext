// onboarding.js — Página de ayuda para instalar el componente host nativo.
//
// El host es auto-instalable (`wireguardext-host install`) y el ID de la
// extensión es fijo (clave pública "key" del manifest), así que el usuario
// solo necesita ejecutar un comando para su SO. La página muestra ese
// comando con un botón de copiar y un botón para comprobar la conexión.

import { applyI18n, t } from "../lib/i18n.js";

applyI18n(document);

// --- Enlaces ---
const SITE_URL = "https://yoprogramo.github.io/wireguardext";
const RELEASES_URL = "https://github.com/yoprogramo/wireguardext/releases/latest";
document.getElementById("releases-link").href = RELEASES_URL;

// --- Comando de instalación según el SO detectado ---
// navigator.platform está deprecated pero sigue disponible; userAgentData es
// la alternativa moderna. Probamos ambas para robustez.
function detectOS() {
  if (navigator.userAgentData?.platform) {
    return navigator.userAgentData.platform.toLowerCase();
  }
  return (navigator.platform || "").toLowerCase();
}

const os = detectOS();
const isWindows = os.includes("win");

const installCmd = isWindows
  ? `irm ${SITE_URL}/install.ps1 | iex`
  : `curl -fsSL ${SITE_URL}/install.sh | bash`;
document.getElementById("install-cmd").textContent = installCmd;

// --- Botón de copiar ---
const btnCopy = document.getElementById("btn-copy");
btnCopy.addEventListener("click", async () => {
  try {
    await navigator.clipboard.writeText(installCmd);
  } catch (_) {
    // Fallback para contextos sin Clipboard API disponible.
    const ta = document.createElement("textarea");
    ta.value = installCmd;
    document.body.appendChild(ta);
    ta.select();
    document.execCommand("copy");
    ta.remove();
  }
  btnCopy.textContent = t("onboarding_copied");
  setTimeout(() => {
    btnCopy.textContent = t("onboarding_copy_btn");
  }, 2000);
});

// --- Botón de comprobación ---
const btnCheck = document.getElementById("btn-check");
const statusMsg = document.getElementById("status-msg");

function sendCommand(command) {
  return new Promise((resolve, reject) => {
    chrome.runtime.sendMessage({ command }, (response) => {
      if (chrome.runtime.lastError) {
        reject(new Error(chrome.runtime.lastError.message));
      } else if (!response?.ok) {
        reject(new Error(response?.error ?? "error"));
      } else {
        resolve(response.data);
      }
    });
  });
}

btnCheck.addEventListener("click", async () => {
  statusMsg.className = "status checking";
  statusMsg.textContent = t("onboarding_status_checking");
  try {
    const status = await sendCommand("getStatus");
    if (status?.hostMissing || !status?.host) {
      statusMsg.className = "status missing";
      statusMsg.textContent = t("onboarding_status_missing");
    } else {
      statusMsg.className = "status ok";
      statusMsg.textContent = t("onboarding_status_ok");
    }
  } catch (e) {
    statusMsg.className = "status missing";
    statusMsg.textContent = t("onboarding_status_missing");
  }
});