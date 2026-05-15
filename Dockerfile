FROM scratch

ENV TZ="Europe/Zurich" \
  LANG="en_US.UTF-8"
EXPOSE 60000
WORKDIR /opt/go/
USER 1001
CMD ["/opt/go/project-operator"]

ADD project-operator /opt/go/
