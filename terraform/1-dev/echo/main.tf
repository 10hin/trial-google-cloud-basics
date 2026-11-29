terraform {
  required_version = ">= 1.11"

  required_providers {
    google = {
      source  = "hashicorp/google"
      version = "~> 8.12"
    }
  }

  backend "gcs" {
    bucket = "trial-gc-basics-dev-state"
    prefix = "1-dev/echo"
  }
}

locals {
  project_id = "trial-gc-basics-dev"
  image      = "${data.google_artifact_registry_repository.echo.location}-docker.pkg.dev/${local.project_id}/${data.google_artifact_registry_repository.echo.repository_id}/echo"
}

provider "google" {
  project = local.project_id
}

data "google_artifact_registry_repository" "echo" {
  location      = "asia-northeast1"
  repository_id = "echo"
}

resource "google_service_account" "build" {
  account_id   = "echo-dev-build"
  display_name = "Echo dev image build"
}

resource "google_project_iam_member" "logging" {
  project = local.project_id
  role    = "roles/logging.logWriter"
  member  = google_service_account.build.member
}

resource "google_artifact_registry_repository_iam_member" "writer" {
  location   = data.google_artifact_registry_repository.echo.location
  repository = data.google_artifact_registry_repository.echo.repository_id
  role       = "roles/artifactregistry.writer"
  member     = google_service_account.build.member
}

resource "google_cloudbuild_trigger" "echo" {
  name            = "echo-dev-image"
  location        = "global"
  service_account = google_service_account.build.id
  filename        = "apps/echo/cloudbuild.dev.yaml"
  included_files  = ["apps/echo/**"]

  github {
    owner = "10hin"
    name  = "trial-google-cloud-basics"

    push {
      branch = "^main$"
    }
  }

  substitutions = {
    _IMAGE = local.image
  }

  depends_on = [
    google_project_iam_member.logging,
    google_artifact_registry_repository_iam_member.writer,
  ]
}
