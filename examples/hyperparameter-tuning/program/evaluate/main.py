import os
import json
import boto3
import io
import numpy as np
import pickle

s3_client = boto3.client("s3")

def main():
    inputs = json.loads(os.getenv("INPUTS"))
    bucket = inputs["bucketName"]

    model_key = inputs["modelKey"]

    X_evaluate = download_from_s3(bucket, "mnist/X_verify.pkl")
    y_evaluate = download_from_s3(bucket, "mnist/y_verify.pkl")

    response = s3_client.get_object(Bucket=bucket, Key=model_key)
    buffer = io.BytesIO(response["Body"].read())
    buffer.seek(0)
    clf = pickle.load(buffer)

    score = clf.score(X_evaluate, y_evaluate)

    key = inputs["bucketKey"]
    s3_client.put_object(Bucket=bucket, Key=key, Body=json.dumps({
        "result": {
            "score": score,
            "modelKey": model_key
        }
    }))



def download_from_s3(bucket, key):
    response = s3_client.get_object(Bucket=bucket, Key=key)
    buffer = io.BytesIO(response["Body"].read())
    buffer.seek(0)
    return np.load(buffer, allow_pickle=True)


if __name__ == "__main__":
    main()