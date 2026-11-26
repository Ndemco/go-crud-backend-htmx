#!/bin/bash
set -e

echo "====> Installing dependencies..."
npm install --no-audit --no-fund

echo "====> Running test suite..."
npx playwright test
