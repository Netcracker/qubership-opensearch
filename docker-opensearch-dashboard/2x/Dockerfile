FROM opensearchproject/opensearch-dashboards:2.19.7@sha256:d43c49f52add7f687e4b079c5caa8d9e95cc52682a089f9ea875bab2d8fd3a12

USER 0:0

RUN yum update --assumeyes --skip-broken \
    && yum clean all \
    && rm -rf /var/cache/yum/*

ADD https://registry.npmjs.org/form-data/-/form-data-4.0.4.tgz /tmp/form-data.tgz
ADD https://registry.npmjs.org/axios/-/axios-0.30.1.tgz /tmp/axios.tgz

RUN rm -rf /usr/share/opensearch-dashboards/node_modules/form-data \
    && mkdir -p /usr/share/opensearch-dashboards/node_modules/form-data \
    && tar -xzf /tmp/form-data.tgz -C /usr/share/opensearch-dashboards/node_modules/form-data --strip-components=1 \
    \
    && rm -rf /usr/share/opensearch-dashboards/plugins/assistantDashboards/node_modules/form-data \
    && mkdir -p /usr/share/opensearch-dashboards/plugins/assistantDashboards/node_modules/form-data \
    && tar -xzf /tmp/form-data.tgz -C /usr/share/opensearch-dashboards/plugins/assistantDashboards/node_modules/form-data --strip-components=1 \
    \
    && rm -rf /usr/share/opensearch-dashboards/plugins/reportsDashboards/node_modules/form-data \
    && mkdir -p /usr/share/opensearch-dashboards/plugins/reportsDashboards/node_modules/form-data \
    && tar -xzf /tmp/form-data.tgz -C /usr/share/opensearch-dashboards/plugins/reportsDashboards/node_modules/form-data --strip-components=1


RUN rm -rf /usr/share/opensearch-dashboards/node_modules/axios \
    && mkdir -p /usr/share/opensearch-dashboards/node_modules/axios \
    && tar -xzf /tmp/axios.tgz -C /usr/share/opensearch-dashboards/node_modules/axios --strip-components=1

RUN rm -f /usr/share/opensearch-dashboards/config/opensearch_dashboards.yml \
    && ln -s /tmp/dashboards/opensearch_dashboards.yml /usr/share/opensearch-dashboards/config/opensearch_dashboards.yml

COPY docker/docker-entrypoint.sh /docker-entrypoint.sh
RUN chmod +x /docker-entrypoint.sh

USER 1000

ENTRYPOINT ["/docker-entrypoint.sh"]
CMD ["opensearch-dashboards"]
