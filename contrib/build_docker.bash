#!/bin/bash
set -e
test ! -d tmp/otools || git -C tmp/otools pull origin master
test -d tmp/otools/.git || git clone https://github.com/aerth/orchard-tools tmp/otools
docker build --network=host -t orchard:tui .
mkdir -p tmp/data
echo built container
test -f ~/.config/orchard/env || echo create ~/.config/orchard/env file to run quick docker test
test ! -f ~/.config/orchard/env || echo docker run --network=host \
	-v /etc/ssl/certs/ca-certificates.crt:/etc/ssl/certs/ca-certificates.crt:ro \
	-v ./tmp/data:/home/username:rw \
	-v ${HOME}/src/otools:/home/username/src/otools:ro \
	--hostname "orchard-os" \
	--env-file ~/.config/orchard/env \
	--rm \
	-a STDIN -a STDOUT -a STDERR \
	-it \
	orchard:tui 
#<<<"Tell me about this machine, environment. What programs are installed, etc"
