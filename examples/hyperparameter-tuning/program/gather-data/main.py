from datasets import load_dataset, Image
import numpy as np
from sklearn.model_selection import train_test_split
import io
import boto3
import json
import os

s3_client = boto3.client("s3")

def main():
    inputs = json.loads(os.getenv("INPUTS"))
    ds = load_dataset("ylecun/mnist") 
    ds = ds.cast_column("image", Image())

    train = ds["train"]
    test = ds["test"]

    X, y = dataset_to_numpy(train)

    # split our training data into train/test split 80/20
    X_train, X_test, y_train, y_test = train_test_split(X, y, test_size=0.2)

    # save the data to s3 
    bucket = inputs["bucketName"]
    save_to_s3(X_train, bucket, "mnist/X_train.pkl")
    save_to_s3(X_test, bucket, "mnist/X_test.pkl")
    save_to_s3(y_train, bucket, "mnist/y_train.pkl")
    save_to_s3(y_test, bucket, "mnist/y_test.pkl")

    # do the same to our test dataset
    X, y = dataset_to_numpy(test)
    save_to_s3(X, bucket, "mnist/X_verify.pkl") 
    save_to_s3(y, bucket, "mnist/y_verify.pkl")

def dataset_to_numpy(dataset):
    X = np.array([
        np.array(img).flatten() / 255.0
        for img in dataset["image"]
    ])
    y = np.array(dataset["label"])
    return X, y

def save_to_s3(data, bucket, key):
    buffer = io.BytesIO()
    np.save(buffer, data, allow_pickle=True)
    s3_client.put_object(Bucket=bucket, Key=key, Body=buffer.getvalue()) 

if __name__ == "__main__":
    main()