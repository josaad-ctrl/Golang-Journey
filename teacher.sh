#!/bin/bash

interview_num=$(find interviews -type f -name "interview*"| xargs grep -l "Church"| sed 's/[^0-9]//g')

echo "$interview_num"

cat interviews/interview-"$interview_num"


echo "$MAIN_SUSPECT"