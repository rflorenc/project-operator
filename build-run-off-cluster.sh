#!/bin/bash

# Manual re-run with:
# export SKIP_WEBHOOK=false; export POD_NAMESPACE=bit-demo; export CONFIG_CONFIGMAP_NAME=project-operator-config; ./project-operator


function check_login {
  oc whoami &> /dev/null
  if [[ ! $? == 0 ]]; then
    echo -e "\n[*] not logged in to cluster"
    echo "[*] exit"
    exit 1
  fi
}

function teardown {
  echo -e "\n[*] make uninstall"
  make uninstall &> /dev/null

  # since we want to run off cluster
  # remove deployment.yaml from helm chart

  echo -e "\n[*] uninstall existing helm release"
  helm uninstall $(helm list|tail -1|awk '{print $1}') &> /dev/null
}

function build_and_run {
  teardown

  bproj=${1}
  bdir=${2}
  bname=${3}

  echo -e "\n[*] make install"
  make install

  echo -e "\n[*] build project-operator"
  make build

  echo -e "\n[*] helm install helm/project-operator --generate-name"
  helm install helm/${bname} --generate-name #--debug

  export SKIP_WEBHOOK=false
  export POD_NAMESPACE=${bproj}
  export CONFIG_CONFIGMAP_NAME=${bname}-config

  echo -e "\n[*] SKIP_WEBHOOK=$SKIP_WEBHOOK POD_NAMESPACE=$POD_NAMESPACE CONFIG_CONFIGMAP_NAME=$CONFIG_CONFIGMAP_NAME ${bdir}/${bname}"
  "${bdir}/${bname}"
}


function run_binary {
  bproj=${1}
  bdir=${2}
  bname=${3}

  export SKIP_WEBHOOK=false
  export POD_NAMESPACE=${bproj}
  export CONFIG_CONFIGMAP_NAME=${bname}-config

  echo -e "\n[*] SKIP_WEBHOOK=$SKIP_WEBHOOK POD_NAMESPACE=$POD_NAMESPACE CONFIG_CONFIGMAP_NAME=$CONFIG_CONFIGMAP_NAME ${bdir}/${bname}"
  "${bdir}/${bname}"
  [[ ! $? -eq 0 ]] && echo -e "\nMust build project-operator first...\nExit"
}


# START
check_login

# if baseproject is not provided in first arg, set bit-demo as default
baseproject=${1:-bit-demo}

# basename=project-operator
# will also be used as helm release name
basename=${PWD##*/}
basedir=$HOME/workspace/bit/${basename}

echo -e "\n[*] oc project ${baseproject}"
oc project "${baseproject}" &> /dev/null

if [[ ! $? == 0 ]]; then
  echo -e "\n[*] project ${baseproject} not found"
  echo "[*] exit"
  exit 1
fi

build_and_run "${baseproject} ${basedir} ${basename}"
