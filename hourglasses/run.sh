#!/bin/bash

if [[ ! -f $1 ]]; then
    echo "'$i' not a valid go file..." >&2
    exit 1
fi

for i in {1..2}
do
    cat "testcases/testcase$i.txt" | go run $1 
done
