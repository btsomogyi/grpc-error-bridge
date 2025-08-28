#!/bin/bash

# gRPC Error Bridge Test Runner
# Comprehensive test execution script for all test categories

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Test configuration
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
TEST_DIR="${PROJECT_ROOT}/tests"
COVERAGE_DIR="${PROJECT_ROOT}/coverage"
REPORT_DIR="${PROJECT_ROOT}/test-reports"

# Create directories
mkdir -p "${COVERAGE_DIR}" "${REPORT_DIR}"

echo -e "${BLUE}🧪 gRPC Error Bridge Test Suite${NC}"
echo "================================="
echo "Project Root: ${PROJECT_ROOT}"
echo "Test Directory: ${TEST_DIR}"
echo ""

# Function to run a test category
run_test_category() {
    local category=$1
    local description=$2
    local test_path=$3
    local extra_args=$4
    
    echo -e "${YELLOW}Running ${description}...${NC}"
    
    if [ -d "${test_path}" ]; then
        if go test ${extra_args} "${test_path}/..." -v -cover -coverprofile="${COVERAGE_DIR}/${category}.out"; then
            echo -e "${GREEN}✅ ${description} passed${NC}"
            return 0
        else
            echo -e "${RED}❌ ${description} failed${NC}"
            return 1
        fi
    else
        echo -e "${YELLOW}⚠️  ${description} directory not found or no Go files yet${NC}"
        return 0
    fi
}

# Function to run benchmarks
run_benchmarks() {
    echo -e "${YELLOW}Running Performance Benchmarks...${NC}"
    
    if [ -d "${TEST_DIR}/benchmarks" ]; then
        if go test -bench=. -benchmem -run=^$ "${TEST_DIR}/benchmarks/..." > "${REPORT_DIR}/benchmarks.txt" 2>&1; then
            echo -e "${GREEN}✅ Benchmarks completed${NC}"
            echo "Results saved to: ${REPORT_DIR}/benchmarks.txt"
        else
            echo -e "${RED}❌ Benchmarks failed${NC}"
            return 1
        fi
    else
        echo -e "${YELLOW}⚠️  Benchmark directory not found${NC}"
    fi
}

# Function to generate coverage report
generate_coverage() {
    echo -e "${YELLOW}Generating coverage report...${NC}"
    
    # Combine all coverage files
    if ls "${COVERAGE_DIR}"/*.out 1> /dev/null 2>&1; then
        echo "mode: set" > "${COVERAGE_DIR}/combined.out"
        tail -n +2 "${COVERAGE_DIR}"/*.out >> "${COVERAGE_DIR}/combined.out"
        
        # Generate HTML coverage report
        go tool cover -html="${COVERAGE_DIR}/combined.out" -o "${REPORT_DIR}/coverage.html"
        
        # Generate summary
        go tool cover -func="${COVERAGE_DIR}/combined.out" > "${REPORT_DIR}/coverage_summary.txt"
        
        echo -e "${GREEN}✅ Coverage report generated${NC}"
        echo "HTML Report: ${REPORT_DIR}/coverage.html"
        echo "Summary: ${REPORT_DIR}/coverage_summary.txt"
        
        # Display coverage summary
        echo ""
        echo -e "${BLUE}Coverage Summary:${NC}"
        tail -5 "${REPORT_DIR}/coverage_summary.txt"
    else
        echo -e "${YELLOW}⚠️  No coverage files found${NC}"
    fi
}

# Function to check test prerequisites
check_prerequisites() {
    echo -e "${YELLOW}Checking prerequisites...${NC}"
    
    # Check if Go is installed
    if ! command -v go &> /dev/null; then
        echo -e "${RED}❌ Go is not installed${NC}"
        exit 1
    fi
    
    echo "Go version: $(go version)"
    
    # Check if we're in a Go module
    if [ ! -f "${PROJECT_ROOT}/go.mod" ]; then
        echo -e "${YELLOW}⚠️  go.mod not found - tests may need adaptation${NC}"
    fi
    
    # Check if services are running (optional)
    check_services_status
    
    echo -e "${GREEN}✅ Prerequisites checked${NC}"
    echo ""
}

# Function to check if services are running
check_services_status() {
    echo "Checking service availability..."
    
    services=("50051:Service A" "50052:Service B" "50053:Service C")
    
    for service_info in "${services[@]}"; do
        port=$(echo "${service_info}" | cut -d: -f1)
        name=$(echo "${service_info}" | cut -d: -f2)
        
        if nc -z localhost "${port}" 2>/dev/null; then
            echo -e "${GREEN}✅ ${name} is running on port ${port}${NC}"
        else
            echo -e "${YELLOW}⚠️  ${name} is not running on port ${port}${NC}"
        fi
    done
}

# Function to run specific test by pattern
run_specific_test() {
    local pattern=$1
    echo -e "${YELLOW}Running tests matching pattern: ${pattern}${NC}"
    
    if go test ./tests/... -v -run "${pattern}"; then
        echo -e "${GREEN}✅ Specific tests passed${NC}"
    else
        echo -e "${RED}❌ Specific tests failed${NC}"
        return 1
    fi
}

# Main execution logic
main() {
    local test_type=${1:-"all"}
    local test_pattern=${2:-""}
    
    check_prerequisites
    
    case "${test_type}" in
        "unit")
            run_test_category "unit" "Unit Tests" "${TEST_DIR}/unit"
            ;;
        "integration")
            run_test_category "integration" "Integration Tests" "${TEST_DIR}/integration"
            ;;
        "e2e")
            run_test_category "e2e" "End-to-End Tests" "${TEST_DIR}/e2e"
            ;;
        "benchmarks")
            run_benchmarks
            ;;
        "coverage")
            generate_coverage
            ;;
        "specific")
            if [ -z "${test_pattern}" ]; then
                echo -e "${RED}❌ Pattern required for specific tests${NC}"
                echo "Usage: $0 specific <pattern>"
                exit 1
            fi
            run_specific_test "${test_pattern}"
            ;;
        "all"|"")
            echo -e "${BLUE}Running all test categories...${NC}"
            echo ""
            
            local failed=0
            
            run_test_category "unit" "Unit Tests" "${TEST_DIR}/unit" || failed=1
            echo ""
            
            run_test_category "integration" "Integration Tests" "${TEST_DIR}/integration" || failed=1
            echo ""
            
            run_test_category "e2e" "End-to-End Tests" "${TEST_DIR}/e2e" || failed=1
            echo ""
            
            run_benchmarks
            echo ""
            
            generate_coverage
            echo ""
            
            if [ ${failed} -eq 0 ]; then
                echo -e "${GREEN}🎉 All tests completed successfully!${NC}"
            else
                echo -e "${RED}💥 Some tests failed!${NC}"
                exit 1
            fi
            ;;
        "help"|"-h"|"--help")
            echo "Usage: $0 [test_type] [pattern]"
            echo ""
            echo "Test Types:"
            echo "  all          - Run all test categories (default)"
            echo "  unit         - Run unit tests only"
            echo "  integration  - Run integration tests only"
            echo "  e2e          - Run end-to-end tests only"
            echo "  benchmarks   - Run performance benchmarks only"
            echo "  coverage     - Generate coverage report only"
            echo "  specific     - Run tests matching a pattern"
            echo "  help         - Show this help message"
            echo ""
            echo "Examples:"
            echo "  $0                          # Run all tests"
            echo "  $0 unit                     # Run unit tests only"
            echo "  $0 specific TestSentinel    # Run tests matching 'TestSentinel'"
            echo "  $0 benchmarks              # Run benchmarks only"
            ;;
        *)
            echo -e "${RED}❌ Unknown test type: ${test_type}${NC}"
            echo "Use '$0 help' for usage information"
            exit 1
            ;;
    esac
}

# Execute main function with all arguments
main "$@"