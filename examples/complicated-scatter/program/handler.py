def start_handler(event, context):
    return { "items": [1,1,1] }

def scatter_handler(event, context):
    item = event["item"]
    return { "item": item+1 }

def addition_handler(event, context):
    return { "addition": 10 }

def follower_handler(event, context):
    item = event["item"]
    addition = event["addition"]
    return { "item": item + addition }

def gather_handler(event, context):
    items = event["item"]
    return { "output": sum(items) }