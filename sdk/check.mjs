import {Client, firstFrame, eventSnapshot} from "./typescript/client.ts";
import assert from "node:assert/strict";
const c = new Client(process.env.OMGP_COMPAT_BASE_URL,process.env.OMGP_TEST_TOKEN);
const key = crypto.randomUUID();
const body = {operation:"image.generate",model:"demo-image",input:[{type:"text",role:"prompt",text:"test"}]};
assert.equal((await c.capabilities(body.model)).model,body.model);
const first = await c.create(body,key,1);
assert.equal((await c.create(body,key)).id,first.id);
const recovered = await c.recover(key);
assert.equal(recovered.id,first.id);
const done = await c.wait(recovered);
const image = firstFrame(done);
assert.equal((await c.asset(image.asset_id)).mime_type, "image/png");
const topic = "generation.snapshot";
const event = {specversion:"1.0", type:topic, subject:"generations/"+done.id, data:{generation:done,revision:done.revision}};
assert.deepEqual(eventSnapshot(first,topic,String(done.revision),event),done);
assert.equal(eventSnapshot(done,topic,String(done.revision),event),done);
assert.throws(()=>eventSnapshot(first,topic,"bad",event));
assert.deepEqual([...(await c.download(image.asset_id)).slice(0,4)],[137,80,78,71]);
if(process.env.OMGP_LAB_PARTIAL){
  const partial=await c.wait(await c.create({...body,model:"lab/partial",parameters:{count:3}},crypto.randomUUID()));
  assert.equal(partial.status,"partial");
  assert.equal(partial.usage.image_count,2);
  assert.equal(firstFrame(partial,2).asset_id,partial.outputs[1].id);
}
console.log("TypeScript SDK OK");
