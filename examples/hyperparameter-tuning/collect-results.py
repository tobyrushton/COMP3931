import requests
from datetime import datetime
import json

# number of combinations that were generated in this run
n_combinations = 45 

# first we need to get the list of invocation ids
response = requests.get("http://localhost:8080/api/invocations")
invocations = response.json()

# select the latest invocation as that's where the results will be for this case
invocation = invocations[0]

# now we need to get the logs for that invocation
response = requests.get(f"http://localhost:8080/api/logs/{invocation}")
logs = response.json()

# get the start and finish times of each node execution 
starts = {}
finishes = {}

for log in logs:
   if log["message"] == "executing node": 
       starts[log["id"]] = log["start_time"]
   elif log["message"] == "finished executing node":
       finishes[log["id"]] = log["finish_time"]

results = []

# now we can calculate the duration of each node execution and store it in the results
for id in starts.keys():
    if id in finishes:
        duration = datetime.fromisoformat(finishes[id]) - datetime.fromisoformat(starts[id])
        results.append((id, duration))

json.dump(results, open(f"results/{n_combinations}-results.json", "w"), indent=4, default=str)