// Sign the exact, final platform binaries in a release output directory.
import { readFileSync, writeFileSync } from "node:fs";
import { join } from "node:path";
import { createHash, sign, createPublicKey } from "node:crypto";
const [build, output, keyPath] = process.argv.slice(2);
const key = readFileSync(keyPath);
const pub = createPublicKey(key).export({format:"der",type:"spki"}).subarray(-32);
if (pub.toString("hex") !== readFileSync("internal/updates/release.pub","utf8").trim()) throw Error("Wrong release key");
const version = Number(readFileSync("internal/updates/update.go","utf8").match(/const Version = (\d+)/)[1]);
for (const [platform,file] of Object.entries({"windows-amd64":"EMPet.exe","darwin-arm64":"arm64","darwin-amd64":"amd64"})){
 const payload=readFileSync(join(build,file));
 const hash=createHash("sha256").update(payload).digest("hex");
 const signature=sign(null,Buffer.from("EM-Pet/"+platform+"/"+version+"/"+hash),key).toString("hex");
 const base=join(output,"EM-Pet-"+platform);
 writeFileSync(base+".bin",payload);
 writeFileSync(base+".json",JSON.stringify({version,hash,signature}));
}
