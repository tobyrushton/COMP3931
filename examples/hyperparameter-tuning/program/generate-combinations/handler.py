import itertools

def handler(event, context):
    params = {
        "C": [0.1, 1, 10],
        "gamma": [0.0001, 0.001, 0.01, 0.1, 1],
        "kernel": ["linear", "rbf"]
    }

    combinations = [
        dict(zip(params.keys(), values))
        for values in itertools.product(*params.values())
    ]

    return {
        "combinations": combinations
    }