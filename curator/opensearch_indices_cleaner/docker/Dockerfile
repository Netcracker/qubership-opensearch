# Package mirror overrides for internal builds. The defaults are the public
# upstreams, so `docker build .` without arguments is unchanged. The base image
# resolves through the Docker daemon registry mirror and stays literal here.
#
# Internal build example:
#   docker build \
#     --build-arg APK_REPO=<mirror>/alpine \
#     --build-arg PIP_INDEX_URL=<mirror>/api/pypi/simple \
#     -t qubership-opensearch-indices-cleaner .
FROM python:3.14-alpine3.24@sha256:648478d95d4e8bc6962522ad90027fbef3ffce2cfe17f964138dfab8f2c5b6c7

ARG APK_REPO=""
ARG PIP_INDEX_URL=https://pypi.org/simple

ENV ELASTICSEARCH_INDICES_CLEANER_HOME=/opt/elasticsearch-indices-cleaner

RUN set -eu; \
    if [ -n "$APK_REPO" ]; then \
      alpine_release="$(cat /etc/alpine-release)"; \
      apk_mirror="${APK_REPO%/}/v${alpine_release%.*}"; \
      printf '%s\n' "$apk_mirror/main" "$apk_mirror/community" > /etc/apk/repositories; \
    fi

COPY docker/requirements.txt ${ELASTICSEARCH_INDICES_CLEANER_HOME}/requirements.txt
COPY docker/docker-entrypoint.sh /
COPY scripts/indices_cleaner.py ${ELASTICSEARCH_INDICES_CLEANER_HOME}/indices_cleaner.py
COPY scripts/indices_cleaner_tests.py ${ELASTICSEARCH_INDICES_CLEANER_HOME}/indices_cleaner_tests.py

# Return back 5.8.1 version for 'elasticsearch-curator' in requirements when 'botocore' version is compatible with 5.8.1 version of 'elasticsearch-curator'
RUN set -x \
    && apk add --upgrade --no-cache build-base binutils apk-tools \
    && pip3 install --upgrade pip setuptools \
    && pip3 install -r ${ELASTICSEARCH_INDICES_CLEANER_HOME}/requirements.txt \
    && rm -rf /var/cache/apk/*

# Upgrade all tools to avoid vulnerabilities
RUN set -x && apk upgrade --no-cache --available

RUN set -x \
    && python3 -m unittest discover -s ${ELASTICSEARCH_INDICES_CLEANER_HOME} -p "*_tests.py"

RUN set -x \
    && for path in \
        /docker-entrypoint.sh \
    ; do \
        chmod +x "$path"; \
        chgrp 0 "$path"; \
    done

USER 1000:0

WORKDIR ${ELASTICSEARCH_INDICES_CLEANER_HOME}

ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["elasticsearch-indices-cleaner"]

