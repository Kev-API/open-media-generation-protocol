import os
import uuid
from omgp import Client, first_frame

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
if os.environ.get("OMGP_LAB_PARTIAL"):
    body.update(model="lab/partial", parameters={"count": 3})
    partial = client.wait(client.create(body,str(uuid.uuid4())))
    assert partial["status"] == "partial" and partial["usage"]["image_count"] == 2
    assert first_frame(partial,2)["asset_id"] == partial["outputs"][1]["id"]
print("Python SDK OK")
