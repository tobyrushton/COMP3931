import matplotlib.pyplot as plt
import numpy as np
import json
from datetime import timedelta, datetime

plt.style.use('seaborn-v0_8-whitegrid')

results_2 = json.load(open("results/2-results.json"))
results_4 = json.load(open("results/4-results.json"))
results_8 = json.load(open("results/8-results.json"))
results_12 = json.load(open("results/12-results.json"))
results_30 = json.load(open("results/30-results.json"))
results_45 = json.load(open("results/45-results.json"))

input_size = ("2", "4", "8", "12", "30", "45")

def get_task_times(results):
    tasks = {}

    for id, duration in results:
        task_id = id.split(":")[0]

        dt = datetime.strptime(duration, "%H:%M:%S.%f").time()
        td = timedelta(hours=dt.hour, minutes=dt.minute, seconds=dt.second, microseconds=dt.microsecond)

        if task_id not in tasks:
            tasks[task_id] = td.total_seconds()
        elif td.total_seconds() > tasks[task_id]:
            tasks[task_id] = td.total_seconds()

    return tasks

task_times_2 = get_task_times(results_2)
task_times_4 = get_task_times(results_4)
task_times_8 = get_task_times(results_8)
task_times_12 = get_task_times(results_12)
task_times_30 = get_task_times(results_30)
task_times_45 = get_task_times(results_45)

results = [task_times_2, task_times_4, task_times_8, task_times_12, task_times_30, task_times_45]

durations = {}

for task_times in results:
    for task_id, duration in task_times.items():
        if task_id not in durations:
            durations[task_id] = np.array([duration])
        else:
            durations[task_id] = np.append(durations[task_id], duration)

fig, ax = plt.subplots()
bottom = np.zeros(len(input_size))

for boolean, duration in durations.items():
    ax.bar(input_size, durations[boolean], bottom=bottom, label=boolean)
    bottom += durations[boolean]

ax.set_xlabel("problem size") 
ax.set_ylabel("time (s)")
ax.legend(bbox_to_anchor=(1, 0.5), fontsize='small')

fig.savefig("results/durations.png", bbox_inches='tight')

# gcp costs for europe-west2 per second
gcp_vcpu_cost = 0.0000216
gcp_memory_cost = 0.0000024

# fargate costs for eu-west-2 per second
fargate_vpcu_cost = 0.04656 / 3600
fargate_memory_cost = 0.00511 / 3600

vpc_cost = 0.005 / 3600

workflow_durations = [sum(task_times.values()) for task_times in results]

# calculate the cost that the container running the engine would cost
container_costs: list[int] = []
for i, result in enumerate(results):
    workflow_time = workflow_durations[i]

    container_cost = (workflow_time * 0.25 * fargate_vpcu_cost) + (workflow_time * 0.5 * fargate_memory_cost) + (workflow_time * vpc_cost)

    container_costs.append(container_cost) 

# calculate the cost of each task and add it up
def get_task_costs(results):
    tasks = {}

    for id, duration in results:
        task_id = id.split(":")[0]

        # we skip these as they are so neglible that it's hard to calculate.
        # generally they are included in the free tier as the execution time is so small.
        if task_id == "generate-combinations" or task_id == "gather-results":
            continue

        dt = datetime.strptime(duration, "%H:%M:%S.%f").time()
        td = timedelta(hours=dt.hour, minutes=dt.minute, seconds=dt.second, microseconds=dt.microsecond) 

        seconds = td.total_seconds()

        if task_id == "train":
            cost = (seconds * 1 * gcp_vcpu_cost) + (seconds * 2 * fargate_memory_cost)
        else:
            cost = (seconds * 1 * fargate_vpcu_cost) + (seconds * 2 * fargate_memory_cost)
        
        if task_id not in tasks:
            tasks[task_id] = cost
        else:
            tasks[task_id] += cost

    total_cost = sum([cost for cost in tasks.values()])
    return total_cost

raw_results = [results_2, results_4, results_8, results_12, results_30, results_45]
# combine our tasks costs and engine cost
for i, result in enumerate(raw_results):
    container_costs[i] += get_task_costs(result)

cost_fig, ax = plt.subplots()
ax.plot(input_size, container_costs)
ax.grid(False)
ax.xaxis.grid(True)
ax2 = ax.twinx()
ax2.grid(False)
ax2.plot(input_size, workflow_durations, color='red')

ax.set_xlabel("problem size")
ax.set_ylabel("cost ($)")
ax2.set_ylabel("workflow duration (s)")

cost_fig.legend(["cost", "duration"], fontsize='small')

cost_fig.savefig("results/costs.png", bbox_inches='tight')