FROM python:3.13-slim
WORKDIR /app
RUN useradd --uid 10001 --create-home app
COPY scorer.py server.py ./
USER app
ENV PYTHONDONTWRITEBYTECODE=1 PYTHONUNBUFFERED=1
EXPOSE 8000
CMD ["python", "server.py"]
