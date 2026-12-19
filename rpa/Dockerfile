# RPA de consulta pública: Python + Chromium + SeleniumBase.
# Imagem não validada no ambiente de desenvolvimento (sem Docker);
# validar o build antes de publicar.
FROM python:3.12-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends chromium \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY pyproject.toml README.md ./
COPY portal_rpa ./portal_rpa
RUN pip install --no-cache-dir . \
    && useradd --create-home rpa \
    && chown -R rpa:rpa /app
USER rpa

EXPOSE 8090
CMD ["portal-rpa", "servir", "--host", "0.0.0.0", "--porta", "8090"]
