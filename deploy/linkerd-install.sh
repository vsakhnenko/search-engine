#!/bin/bash

set -e

echo "Installing Linkerd..."

# Install Gateway API CRDs (required by Linkerd)
echo "1. Installing Gateway API CRDs..."
kubectl apply --server-side -f https://github.com/kubernetes-sigs/gateway-api/releases/download/v1.4.0/standard-install.yaml

# Install Linkerd CRDs first
echo "2. Installing Linkerd CRDs..."
linkerd install --crds | kubectl apply -f -

# Install Linkerd control plane
echo "3. Installing Linkerd control plane..."
linkerd install --set proxyInit.runAsRoot=true | kubectl apply -f -

# Wait for Linkerd to be ready
echo "4. Waiting for Linkerd to be ready..."
linkerd check

# Install Linkerd Viz (optional, for observability)
echo "5. Installing Linkerd Viz dashboard..."
linkerd viz install | kubectl apply -f -

echo "Linkerd installation complete!"
