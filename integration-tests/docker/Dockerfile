# Package mirror overrides for internal builds. The defaults are the public
# upstreams, so `docker build .` without arguments is unchanged. The base image
# resolves through the Docker daemon registry mirror and stays literal here.
#
# Internal build example:
#   docker build \
#     --build-arg APK_REPO=<mirror>/alpine \
#     --build-arg PIP_INDEX_URL=<mirror>/api/pypi/simple \
#     -t qubership-opensearch-integration-tests .
FROM ghcr.io/netcracker/qubership-docker-integration-tests:0.6.5@sha256:7f4070248d6b76d647dbf07b99a23d17c53786526ca85182d5627c2a0aa50d3e
USER root

ARG APK_REPO=""
ARG PIP_INDEX_URL=https://pypi.org/simple

RUN set -eu; \
    if [ -n "$APK_REPO" ]; then \
      alpine_release="$(cat /etc/alpine-release)"; \
      apk_mirror="${APK_REPO%/}/v${alpine_release%.*}"; \
      printf '%s\n' "$apk_mirror/main" "$apk_mirror/community" > /etc/apk/repositories; \
    fi

ENV ROBOT_OUTPUT=/opt/robot/output \
    SERVICE_CHECKER_SCRIPT=${ROBOT_HOME}/opensearch_pods_checker.py \
    STATUS_CUSTOM_RESOURCE_GROUP=apps \
    STATUS_CUSTOM_RESOURCE_VERSION=v1 \
    STATUS_CUSTOM_RESOURCE_PLURAL=deployments \
    SERVICE_CHECKER_SCRIPT_TIMEOUT=600

RUN mkdir -p ${ROBOT_OUTPUT}

COPY docker/requirements.txt ${ROBOT_HOME}/requirements.txt
COPY docker/opensearch_pods_checker.py ${ROBOT_HOME}/opensearch_pods_checker.py
COPY robot ${ROBOT_HOME}

RUN chmod -R 775 ${ROBOT_HOME}/tests/opensearch/ha/test-data-resources/*

RUN set -x \
    && pip3 install -r ${ROBOT_HOME}/requirements.txt \
    && apk add --no-cache curl \
    && rm -rf /var/cache/apk/*

RUN apk add --update --upgrade --no-cache \
    libcurl curl

RUN set -x && apk add --update --no-cache apk-tools && apk upgrade --no-cache --available

RUN chown -R 1000:0 ${ROBOT_HOME} && chmod -R 775 ${ROBOT_HOME}

USER 1000:0

EXPOSE 8080
VOLUME ["${ROBOT_OUTPUT}"]
