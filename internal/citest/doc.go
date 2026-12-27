// Package citest holds the tests of the CI helper scripts in scripts/. It has
// no production code: the tests run each script against fake docker and go
// commands. The tests of the Python scripts skip where python3 is missing,
// unless CI_REQUIRE_PYTHON3 is 1: then a missing python3 fails them.
package citest
