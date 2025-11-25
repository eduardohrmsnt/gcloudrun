#!/bin/bash

set -e

if [ -z "$WEATHER_API_KEY" ]; then
  echo "Error: WEATHER_API_KEY environment variable is not set"
  exit 1
fi

if [ -z "$PROJECT_ID" ]; then
  echo "Error: PROJECT_ID environment variable is not set"
  exit 1
fi

echo "Building and deploying to Google Cloud Run..."

gcloud builds submit \
  --config=cloudbuild.yaml \
  --substitutions=_WEATHER_API_KEY="$WEATHER_API_KEY" \
  --project="$PROJECT_ID"

echo "Deployment completed successfully!"

