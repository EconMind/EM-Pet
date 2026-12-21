// Sign the exact, final platform binaries in a release output directory.
import { readFileSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join } from "node:path";
import { createHash, sign, createPublicKey } from "node:crypto";
const [build, output, keyPath] = process.argv.slice(2);
// Use the final signed executable for both the initial download and updates.
const windows = join(output, "EM-Pet-Windows-x64.exe");
execFileSync("signtool.exe", ["verify", "/pa", "/all", "/tw", windows], {
  stdio: "inherit",
});
const key = readFileSync(keyPath);
const pub = createPublicKey(key).export({format:"der",type:"spki"}).subarray(-32);
if (pub.toString("hex") !== readFileSync("internal/updates/release.pub","utf8").trim()) throw Error("Wrong release key");
const version = Number(readFileSync("internal/updates/update.go","utf8").match(/const Version = (\d+)/)[1]);
for (const [platform,file] of Object.entries({"windows-amd64":windows,"darwin-arm64":join(build,"arm64"),"darwin-amd64":join(build,"amd64")})){
 const payload=readFileSync(file);
 const hash=createHash("sha256").update(payload).digest("hex");
 const signature=sign(null,Buffer.from("EM-Pet/"+platform+"/"+version+"/"+hash),key).toString("hex");
 const base=join(output,"EM-Pet-"+platform);
 writeFileSync(base+".bin",payload);
 writeFileSync(base+".json",JSON.stringify({version,hash,signature}));
}
