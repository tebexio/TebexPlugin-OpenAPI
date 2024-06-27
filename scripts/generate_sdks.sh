#!/bin/bash

rm -rf ../sdks
mkdir -p ../sdks
openapi-generator-cli validate -i ../plugin-api.yaml

echo "Generating SDKs..."
openapi-generator-cli generate -i ../plugin-api.yaml -o ../sdks/cpp-ue4 --api-package TebexPlugin --package-name TebexPlugin -g cpp-ue4 --invoker-package TebexPlugin --additional-properties=unrealModuleName=Tebex,cppNamespace=tebex::pluginapi,modelNamePrefix=Tbx

wait
echo "---------------------"
echo "Generation completed."