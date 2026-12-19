FROM opensearchproject/opensearch-dashboards:3.10.0@sha256:e4370aec7ab2eef7b99678101d0fa0c686669f3d85817bfefc97f5822ac05393

USER 0

RUN yum update --assumeyes --skip-broken \
    && yum clean all \
    && rm -rf /var/cache/yum/*

RUN rm -f /usr/share/opensearch-dashboards/config/opensearch_dashboards.yml \
    && ln -s /tmp/dashboards/opensearch_dashboards.yml /usr/share/opensearch-dashboards/config/opensearch_dashboards.yml

COPY docker/docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

USER 1000

ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["opensearch-dashboards"]
