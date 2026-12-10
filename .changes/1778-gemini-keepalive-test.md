### Stabilize the Gemini keep-alive integration test

Backport the Gemini test fix from luqman-v1/9router-go#1778. The test uses
a shorter heartbeat interval and keeps the production interval at 15 seconds.
