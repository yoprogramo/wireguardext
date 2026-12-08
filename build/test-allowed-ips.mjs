import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// Los módulos de la extensión son ES modules, sin package.json de Node.
const validateSource = await readFile(new URL("../extension/lib/validate.js", import.meta.url), "utf8");
const validateURL = `data:text/javascript;base64,${Buffer.from(validateSource).toString("base64")}`;
const { validateProfile } = await import(validateURL);
const confSource = (await readFile(new URL("../extension/lib/conf.js", import.meta.url), "utf8"))
  .replace('"./validate.js"', JSON.stringify(validateURL));
const { importConfFiles, profileToConf } = await import(`data:text/javascript;base64,${Buffer.from(confSource).toString("base64")}`);

const key = "A".repeat(43) + "=";
const conf = `[Interface]\nPrivateKey = ${key}\nAddress = 10.0.0.2/32, fd00::2/128\nDNS = 1.1.1.1, 8.8.8.8\n[Peer]\nPublicKey = ${key}\nEndpoint = 127.0.0.1:51820\nAllowedIPs = 0.0.0.0/0, ::/0\n`;
const [result] = await importConfFiles([{ name: "vpn.conf", text: async () => conf }]);
assert.equal(result.error, undefined);
assert.equal(result.profile.interface.address, "10.0.0.2/32, fd00::2/128");
assert.equal(result.profile.peer.allowedIPs, "0.0.0.0/0, ::/0");
assert.match(profileToConf(result.profile), /Address = 10\.0\.0\.2\/32, fd00::2\/128/);
assert.match(profileToConf(result.profile), /AllowedIPs = 0\.0\.0\.0\/0, ::\/0/);
for (const value of ["0.0.0.0/0,", "0.0.0.0/0, ::/129", "0.0.0.0/0, invalid::/0", "10.0.0.0/"]) {
  result.profile.peer.allowedIPs = value;
  assert.ok(validateProfile(result.profile).errors.allowedIPs, `Debe rechazarse ${value}`);
}
result.profile.peer.allowedIPs = "0.0.0.0/0, ::/0";
for (const value of ["10.0.0.2/32,", "10.0.0.2/32, fd00::2/129", "invalid::/128"]) {
  result.profile.interface.address = value;
  assert.ok(validateProfile(result.profile).errors.address, `Debe rechazarse ${value}`);
}
result.profile.interface.address = "fd00::2/128";
result.profile.interface.dns = "2606:4700:4700::1111";
assert.equal(validateProfile(result.profile).valid, true);
const [repeated] = await importConfFiles([{ name: "vpn.conf", text: async () => conf.replace("Address = 10.0.0.2/32, fd00::2/128", "Address = 10.0.0.2/32\nAddress = fd00::2/128") }]);
assert.equal(repeated.profile.interface.address, "10.0.0.2/32, fd00::2/128");
console.log("Address y AllowedIPs: importación, exportación y validación correctas");
