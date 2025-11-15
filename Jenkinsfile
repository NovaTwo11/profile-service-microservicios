pipeline {
    agent any

    environment {
        DOCKER_IMAGE = "profile-service-go"
        SONAR_PROJECT_KEY = "profile-service-go"
    }

    stages {
        stage('Checkout') {
            steps {
                checkout scm
            }
        }

        stage('Go Build') {
            agent {
                docker { image 'golang:1.21-alpine' }
            }
            steps {
                sh 'go mod download'
                sh 'go build -v ./'
            }
        }

        stage('Go Test') {
            agent {
                docker { image 'golang:1.21-alpine' }
            }
            steps {
                // (Opcional) Ejecuta tests si los tienes
                // sh 'go test -v ./...'
                echo "Saltando tests (configurar 'go test' aquí)..."
            }
        }

        // (Opcional) SonarQube para Go
        // Necesitarías 'sonar-scanner' en tu agente Jenkins

        stage('Build Docker Image') {
            steps {
                script {
                    def appImage = docker.build("${DOCKER_IMAGE}:${env.BUILD_NUMBER}", '.')
                    docker.image(appImage.id).tag("${DOCKER_IMAGE}:latest")
                }
            }
        }
    }

    post {
        always {
            cleanWs()
        }
    }
}