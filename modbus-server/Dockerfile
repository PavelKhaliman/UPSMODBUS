FROM python:3.11-slim

WORKDIR /app

RUN pip install --no-cache-dir pymodbus==2.5.3

COPY server.py /app/server.py

EXPOSE 1502

CMD ["python", "/app/server.py"]


