def handler(event, context):
    results = event["result"]

    highest_idx = 0  
    for i in range(1, len(results)):
        if results[i]["score"] > results[highest_idx]["score"]:
            highest_idx = i
    
    return results[highest_idx]