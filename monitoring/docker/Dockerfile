# Package mirror overrides for internal builds. The defaults are the public
# upstreams, so `docker build .` without arguments is unchanged. The base image
# resolves through the Docker daemon registry mirror and stays literal here.
#
# Internal build example:
#   docker build \
#     --build-arg APK_REPO=<mirror>/alpine \
#     --build-arg PIP_INDEX_URL=<mirror>/api/pypi/simple \
#     -t qubership-opensearch-monitoring .
FROM telegraf:1.40-alpine@sha256:cf86d98a43dc341ef551f0ed9e7d0e77363ef8be1de2fb6de4fb4103fb415da1

ARG APK_REPO=""
ARG PIP_INDEX_URL=https://pypi.org/simple

ENV ELASTICSEARCH_MONITORING_HOME=/opt/elasticsearch-monitoring \
    MONITORING_LOGS=/tmp/monitoring/logs

RUN set -eu; \
    if [ -n "$APK_REPO" ]; then \
      alpine_release="$(cat /etc/alpine-release)"; \
      apk_mirror="${APK_REPO%/}/v${alpine_release%.*}"; \
      printf '%s\n' "$apk_mirror/main" "$apk_mirror/community" > /etc/apk/repositories; \
    fi

RUN mkdir -p ${ELASTICSEARCH_MONITORING_HOME}

COPY docker/config/requirements.txt ${ELASTICSEARCH_MONITORING_HOME}/requirements.txt
COPY exec-scripts/ ${ELASTICSEARCH_MONITORING_HOME}/exec-scripts/
COPY docker/docker-entrypoint.sh /docker-entrypoint.sh

RUN set -x \
    && apk add --update --no-cache \
         bash \
         tini \
         python3 \
         apk-tools \
         busybox

# Upgrade all tools to avoid vulnerabilities
RUN set -x && apk upgrade --no-cache --available

RUN rm /usr/lib/python3.12/EXTERNALLY-MANAGED

# Install misc tools
RUN set -x \
    && python3 -m ensurepip \
    && rm -r /usr/lib/python*/ensurepip \
    && pip3 install --upgrade pip setuptools \
    && pip3 install -r ${ELASTICSEARCH_MONITORING_HOME}/requirements.txt \
    && pip3 install --upgrade urllib3 \
    && chmod -R 777 ${ELASTICSEARCH_MONITORING_HOME}/exec-scripts \
    && chmod +x /docker-entrypoint.sh \
    && python3 -m unittest discover -s ${ELASTICSEARCH_MONITORING_HOME}/exec-scripts -p "test_*.py" \
    && rm -fr ${ELASTICSEARCH_MONITORING_HOME}/exec-scripts/test_*.py \
    && rm -fr ${ELASTICSEARCH_MONITORING_HOME}/exec-scripts/test_resources \
    && rm -rf /var/cache/apk/*

WORKDIR ${ELASTICSEARCH_MONITORING_HOME}

#Telegraf try to read this file and throw exception, because this file doesn't exist
RUN touch /var/run/utmp

USER 1000:0

ENTRYPOINT ["/docker-entrypoint.sh"]
