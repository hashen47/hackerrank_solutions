#!/bin/bash

if [[ -e $1 ]]; then
    testfiles=$(ls -al data | egrep -o "\w*\.txt")
    for file in $testfiles
    do
        cat data/$file | go run $1
    done
else
    echo "$1 is not a file"
fi
