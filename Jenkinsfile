@Library("jenkins-shared-library") _

@groovy.transform.Field
def jobContext

jobContext = getInitialJobContext()

defaultProperties()

jobContext.goApplicationName = 'project-operator'

openshift.withCluster() {
    openshift.withProject() {
        node() {
            stage("Setup") {
                deleteDir()
                // get url of the image stream registry
                jobContext.registry = getImageStreamRegistryUrl(jobContext.goApplicationName)
                jobContext.dockerToken = getDockerToken()

                jobContext.buildConfigName = jobContext.goApplicationName.replaceAll('[0-9]', '') + '-build'

                jobContext.goVersion = "1.16"
                jobContext.imageMajorVersion = "1.0.0"
                jobContext.imageVersion = "v${jobContext.imageMajorVersion}"
                jobContext.tagName = "${jobContext.imageVersion}-${jobContext.currentBuildVersion}"

                addInfoBadge id: 'imageTag', text: "artifactory.example.net/ocp/${jobContext.goApplicationName}:${jobContext.imageVersion}"
            }
        }

        withCredentials([usernameColonPassword(credentialsId: getCredentialsWithNamespace('artifactory-encrypted'), variable: 'ARTIFACTORY')]) {
            pipelinePod("artifactory.example.net/ocp/jenkins-agent-go:${jobContext.goVersion}", { pp ->
                pp.asJnlpAgent()
                pp.envVars = [envVar(key: 'GOOS', value: 'linux'),
                              envVar(key: 'GOARCH', value: 'amd64'),
                              // needed for static linking
                              envVar(key: 'CGO_ENABLED', value: '0'),
                              envVar(key: 'GO111MODULE', value: 'on'),
                              // silence ginkgo deprecations
                              envVar(key: 'ACK_GINKGO_DEPRECATIONS', value: '1.16.2'),
                              envVar(key: 'GOPROXY', value: "https://${env.ARTIFACTORY}@artifactory.example.net/artifactory/api/go/go-virtual"),
                              envVar(key: 'GOPRIVATE', value: '*.example.net')
                ]
                pp.volumes = [persistentVolumeClaim(claimName: 'go-mod', mountPath: '/var/local/go/pkg/mod', readOnly: false)]
                pp.resourceLimitCpu = '4000m'
            }) {
                srcPath = sh(returnStdout: true, script: "echo \"\${GOPATH}/src/github.com/bit/${jobContext.goApplicationName}\"").trim()
                sh "mkdir -p ${srcPath}"
                dir(srcPath) {

                    checkout scm
                    jobContext.gitRevision = currentGit.revision()
                    jobContext.gitBranch = currentGit.branch()
                    currentBuild.displayName = "${currentBuild.displayName} ${jobContext.gitBranch} ${jobContext.tagName}"
                    echo "Current Branch: ${jobContext.gitBranch} / Revision ${jobContext.gitRevision}"

                    // use ssh key for bit dependencies
                    sshagent([getCredentialsWithNamespace('ocp-bitbucket')]) {

                        stage("Test") {
                            def helmVersion = 'v3.5.4'
                            def helm = globalTool(
                                    name: "helm-${helmVersion}",
                                    homeVariablePrefix: 'HELM',
                                    binDir: '',
                                    url: "opensource-generic-release-local/helm/${helmVersion}/helm-${helmVersion}-linux-amd64.tar.gz",
                                    archiveSubdir: 'linux-amd64',
                                    replace: true
                            )
                            withGlobalTools([helm]) {
                                try {
                                    sh 'make test'
                                } finally {
                                    junit allowEmptyResults: false, testResults: "**/junit.xml"
                                }
                            }
                        }
                        stage("gosec") {
                            sh 'make gosec'
                        }

                        stage("Build operator") {
                            sh "go build -ldflags \"-X github.com/bit/${jobContext.goApplicationName}/version.Version=${jobContext.imageVersion} -X github.com/bit/${jobContext.goApplicationName}/version.Build=${jobContext.currentBuildVersion}\" -a -installsuffix cgo -o ${jobContext.goApplicationName} main.go"
                        }

                        stage("Process Artifacts") {
                            sh "upx ${jobContext.goApplicationName}"
                            stash name: 'application', includes: "${jobContext.goApplicationName},Dockerfile"
                        }
                    }
                }
            }
        }

        node("master") {
            stage("Build image") {
                unstash 'application'
                sh "chmod +x ${jobContext.goApplicationName}"
                runBinaryBuild(buildConfig: "${jobContext.goApplicationName}-build")
            }

            stage('Merge develop to master') {
                sshagent([getCredentialsWithNamespace('ocp-bitbucket')]) {
                    sh "rm -Rf merge-checkout"
                    sh "git clone ${currentGit.repo()} merge-checkout"
                    dir('merge-checkout') {
                        if (jobContext.gitBranch == 'develop') {
                            sh "git push origin ${jobContext.gitRevision}:master"
                        }
                        sh "git tag -a ${jobContext.tagName} ${jobContext.gitRevision} -m 'Release ${jobContext.goApplicationName}:${jobContext.tagName}'"
                        sh "git push origin ${jobContext.tagName}"
                    }
                }
            }
        }
        stage("Promote images") {
            imageMgmtNode(
                    dockerToken: jobContext.dockerToken,
                    artifactoryBasicAuth: getCredentialsWithNamespace('artifactory'),
                    pipelinePodName: "ocp-imagemgmt") {
                copyAndPromote(jobContext, jobContext.imageVersion)
                // copyAndPromote(jobContext, "${jobContext.imageVersion}-${jobContext.currentBuildVersion}")
            }
        }
    }
}

def copyAndPromote(jobContext, tag) {
    sh "skopeoCopy.sh -f ${jobContext.registry}:latest -t ocp-docker-release-local.artifactory.example.net/ocp/${jobContext.goApplicationName}:${tag}"
}
