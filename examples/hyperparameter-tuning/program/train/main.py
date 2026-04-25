import os
import json
import boto3
import io
import numpy as np
from sklearn import svm
import pickle

s3_client = boto3.client("s3")

def main():
    inputs = json.loads(os.getenv("INPUTS"))
    bucket = inputs["bucketName"]

    # download the data from s3
    X_train = download_from_s3(bucket, "mnist/X_train.pkl")
    y_train = download_from_s3(bucket, "mnist/y_train.pkl")
    X_test = download_from_s3(bucket, "mnist/X_test.pkl")
    y_test = download_from_s3(bucket, "mnist/y_test.pkl")

    # get our hyperparameters from the input
    params = inputs["item"] 
    C = params["C"]
    gamma = params["gamma"]
    kernel = params["kernel"]

    # train the model
    clf = svm.SVC(
        C=C, 
        gamma=gamma, 
        kernel=kernel,
        max_iter=200
    )
    clf.fit(X_train, y_train)

    # evaluate the model
    score = clf.score(X_test, y_test)

    # save the model to s3
    name = f"model_C{C}_gamma{gamma}_kernel{kernel}.pkl"
    buffer = io.BytesIO()
    pickle.dump(clf, buffer)
    s3_client.put_object(Bucket=bucket, Key=f"models/{name}", Body=buffer.getvalue())

    key = inputs["bucketKey"]
    s3_client.put_object(Bucket=bucket, Key=key, Body=json.dumps({
        "result": {
            "score": score,
            "params": params,
            "modelKey": f"models/{name}"
        }
    }))

def download_from_s3(bucket, key):
    response = s3_client.get_object(Bucket=bucket, Key=key)
    buffer = io.BytesIO(response["Body"].read())
    buffer.seek(0)
    return np.load(buffer, allow_pickle=True)

if __name__ == "__main__":
    main()