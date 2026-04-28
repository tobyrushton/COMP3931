import itertools

# params used for 2 combinations
# params = {
#     "C": [0.1],
#     "gamma": [0.001, 0.01],
#     "kernel": ["linear"]
# }

# params used for 4 combinations
# params = {
#     "C": [0.1, 1],
#     "gamma": [0.001, 0.01],
#     "kernel": ["linear"]
# }

# params used for 8 combinations
# params = {
#     "C": [0.1, 1],
#     "gamma": [0.001, 0.01],
#     "kernel": ["linear", "rbf"]
# }


# params used for 12 combinations
# params = {
#     "C": [0.1, 1],
#     "gamma": [0.001, 0.01, 0.1],
#     "kernel": ["linear", "rbf"]
# } 

# params used for 30 combinations
# params = {
#     "C": [0.1, 1, 10],
#     "gamma": [0.0001, 0.001, 0.01, 0.1, 1],
#     "kernel": ["linear", "rbf"]
# }

#  params used for 45 combinations
params = {
    "C": [0.1, 1, 10],
    "gamma": [0.0001, 0.001, 0.01, 0.1, 1],
    "kernel": ["linear", "rbf", "poly"]
}


def handler(event, context):
    combinations = [
        dict(zip(params.keys(), values))
        for values in itertools.product(*params.values())
    ]

    return {
        "combinations": combinations
    }