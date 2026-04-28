import functions_framework

@functions_framework.http
def gather_results(request):
    inputs = request.get_json()
    results = inputs["result"]

    highest_idx = 0  
    for i in range(1, len(results)):
        if results[i]["score"] > results[highest_idx]["score"]:
            highest_idx = i
    
    return results[highest_idx]