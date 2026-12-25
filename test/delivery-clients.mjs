// A local HTTP recorder exercises both SDKs. It cannot deliver a real webhook.
import assert from "node:assert/strict";
import {createServer} from "node:http";
import {execFile} from "node:child_process";
import {promisify} from "node:util";
import {Client} from "../sdk/typescript/client.ts";

const seen = [];
const base = "/v1/webhook-destinations/whd_1/deliveries";
const server = createServer(async (req,res) => {
  let body = "";
  for await (const chunk of req) body += chunk;
  seen.push([req.method,req.url,body,req.headers["omgp-version"],req.headers.authorization]);
  const time = "2026-12-25T12:00:00Z";
  const row = {id:"evt_2",destination_id:"whd_1",attempts:1,next_at:time,created_at:time,updated_at:time};
  res.writeHead(req.method === "POST" ? 202 : 200, {"Content-Type":"application/json","OMGP-Version":"v0.1.0-draft"});
  res.end(JSON.stringify(req.url.includes("?") ? {data:[row], next_cursor:null} : row));
});
await new Promise(resolve => server.listen(0,"127.0.0.1",resolve));
try {
  const origin = "http://127.0.0.1:" + server.address().port;
  const client = new Client(origin,"fixture");
  assert.equal((await client.deliveries("whd_1",2,"evt_1")).data[0].id,"evt_2");
  assert.equal((await client.delivery("whd_1","evt_2")).attempts,1);
  assert.equal((await client.redeliver("whd_1","evt_2")).id,"evt_2");
  await assert.rejects(client.deliveries("whd_1",0), RangeError);
  const code = [
    'import sys',
    'sys.path.insert(0,"sdk/python")',
    'from omgp import Client',
    'c = Client(sys.argv[1], "fixture")',
    'assert c.deliveries("whd_1",2,"evt_1")["data"][0]["id"] == "evt_2"',
    'assert c.delivery("whd_1","evt_2")["attempts"] == 1',
    'assert c.redeliver("whd_1","evt_2")["id"] == "evt_2"',
    'try: c.deliveries("whd_1",0)',
    'except ValueError: pass',
    'else: raise AssertionError("accepted invalid limit")',
  ].join("\n");
  await promisify(execFile)("python3",["-I","-B","-c",code,origin],
    {env:{...process.env,no_proxy:"127.0.0.1",NO_PROXY:"127.0.0.1"}});
  const expected = [["GET",base+"?limit=2&cursor=evt_1"],["GET",base+"/evt_2"],["POST",base+"/evt_2/redeliver"]]
    .map(row => [...row,"","v0.1.0-draft","Bearer fixture"]);
  assert.deepEqual(seen,[...expected,...expected]);
  console.log("Delivery clients passed for TypeScript and Python");
} finally {
  server.close();
}
