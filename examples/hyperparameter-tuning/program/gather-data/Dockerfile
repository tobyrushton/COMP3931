FROM python:3.14-slim

ADD requirements.txt .

RUN pip install -r requirements.txt

ADD main.py .

CMD [ "python",  "./main.py" ]