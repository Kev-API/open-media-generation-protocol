import os
import uuid
from omgp import Client, first_frame, event_snapshot

client = Client(os.environ["OMGP_COMPAT_BASE_URL"], os.environ["OMGP_TEST_TOKEN"])
key = str(uuid.uuid4())
model = "demo-image"
assert client.capabilities(model)["model"] == model
body = {"operation":"image.generate", "model":model,
        "input":[{"type":"text","role":"prompt","text":"test"}]}
job = client.create(body, key, wait=1)
other = client.recover(key)
assert other["id"] == job["id"] == client.create(body,key)["id"]
complete = client.wait(other)
frame = first_frame(complete)
assert client.download(frame["asset_id"]).startswith(b"\x89PNG")
assert client.asset(frame["asset_id"])["mime_type"] == "image/png"
topic = "generation.snapshot"
cursor = str(complete["revision"])
event = {"specversion":"1.0","type":topic,"subject":"generations/"+complete["id"],
         "data":{"generation":complete,"revision":complete["revision"]}}
assert event_snapshot(job, topic, cursor, event) == complete
assert event_snapshot(complete, topic, cursor, event) is complete
try:
    event_snapshot(job, topic, cursor, {**event, "subject":"generations/other"})
except ValueError:
    pass
else:
    raise AssertionError("cross-generation event accepted")
if os.environ.get("OMGP_LAB_PARTIAL"):
    body.update(model="lab/partial", parameters={"count": 3})
    partial = client.wait(client.create(body,str(uuid.uuid4())))
    assert partial["status"] == "partial" and partial["usage"]["image_count"] == 2
    assert first_frame(partial,2)["asset_id"] == partial["outputs"][1]["id"]
print("Python SDK OK")
