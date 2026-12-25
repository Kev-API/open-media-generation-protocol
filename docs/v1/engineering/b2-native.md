# Native video profiles, revision 1

The draft adds a MiniMax V2 text-to-video route alongside the existing Wan image and first-frame routes. No client wire changes. The host selects a profile and pins its revision. Installations opt in to each route independently.

| Profile | Request | Completion |
|---|---|---|
| minimax | MiniMax-H3, one prompt, 4–15 whole seconds, silent 768P 16∶9 | Poll the returned task ID, check the task and acquire its temporary HTTPS URL without credentials |
| wan | One image, or one private PNG first frame and a prompt for video | Poll the regional asynchronous service and copy verified bytes into private storage |

Client → host → one create → persist ID → poll → validate media → expose asset.

A lost submission response leaves acceptance unknown. Recover the generation by key. Do not resubmit. A conflicting task identity cannot deliver an output. A delete operation can erase completed jobs, so cancellation remains unavailable. Vendor usage can include inputs and never overrides measured output.

See the vendor [create](https://platform.minimax.cn/docs/api-reference/video-generation-v2-create), [query](https://platform.minimax.cn/docs/api-reference/video-generation-v2-query) and [delete](https://platform.minimax.cn/docs/api-reference/video-generation-v2-delete) contracts. Controlled HTTP and PostgreSQL tests establish interoperability only. Operators verify availability, permissions and costs before enabling live traffic.
