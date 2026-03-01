\# Texas Hold'em API (Exercise 2)



Public API base URL:

http://34.40.103.245



\## Endpoints



\### POST /evaluate

Evaluates a 7-card hand.



Example:

```powershell

Invoke-RestMethod -Uri "http://34.40.103.245/evaluate" -Method POST -ContentType "application/json" -Body '{"cards":\["HA","HK","HQ","HJ","HT","H9","H8"]}'

