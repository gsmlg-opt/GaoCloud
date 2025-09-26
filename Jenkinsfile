pipeline {
  agent any
  stages {
    stage('sync submodule') {
      steps {
        sh 'git submodule update --init'
      }
    }
    stage('make ui') {
      steps {
        sh 'cd ui && make build-image'
      }
    }
    stage('make gaocloud') {
      steps {
        sh 'make docker'
      }
    }
  }
}