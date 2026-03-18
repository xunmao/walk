#!/bin/bash

# Generate test data for TestFilterOut and TestRun
rm -rf testdata # Remove existing testdata directory
mkdir -p testdata
echo "Just a test." > testdata/dir.log
echo "Just an another test." > testdata/dir.txt
mkdir -p testdata/dir2
touch testdata/dir2/script.sh

# Generate test data for integration tests
rm -rf temp # Remove existing temp directory
mkdir -p temp/testdir/{text,logs}
touch temp/testdir/file1.txt
touch temp/testdir/text/{text1,text2,text3}.txt
touch temp/testdir/logs/{log1,log2,log3}.log

# Generate a large file
truncate -s 2M temp/largefile.txt

# Create an empty directory
mkdir -p temp/emptydir
mkdir -p temp/testdir/emptydir