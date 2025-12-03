#!/usr/bin/env bash

go mod tidy
goimports -w .
