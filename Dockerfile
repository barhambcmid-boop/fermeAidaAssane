FROM python:3.12-slim

WORKDIR /app

# Dépendances système
RUN apt-get update && apt-get install -y --no-install-recommends \
    && rm -rf /var/lib/apt/lists/*

# Dépendances Python
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Code source
COPY manage.py .
COPY projetFermeAidaAssane/ projetFermeAidaAssane/
COPY ferme/ ferme/

# Fichiers statiques
RUN python manage.py collectstatic --noinput

ENV PORT=8080
EXPOSE 8080

CMD exec gunicorn --bind 0.0.0.0:$PORT --workers 2 --timeout 60 projetFermeAidaAssane.wsgi:application
