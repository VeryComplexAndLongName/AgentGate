FROM mcr.microsoft.com/playwright:v1.66.0-noble
# The shared runner sources a Python admission client before every Bash step.
RUN apt-get update -o Acquire::Retries=2 \
 && apt-get install -y --no-install-recommends python3 \
 && python3 -c "import json, socket, sys, time" \
 && apt-get clean \
 && rm -rf /var/lib/apt/lists/*
