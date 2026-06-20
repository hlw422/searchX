#!/bin/bash

# SearchX Performance Test Script
# This script runs performance tests against SearchX platform

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Default values
BASE_URL=${BASE_URL:-"http://localhost:8080"}
TEST_TYPE=${TEST_TYPE:-"load"}
DURATION=${DURATION:-"5m"}
VUS=${VUS:-"50"} # Virtual Users
REPORT_DIR=${REPORT_DIR:-"./performance-reports"}

# Function to print colored output
print_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

print_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

print_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Function to check prerequisites
check_prerequisites() {
    print_info "Checking prerequisites..."

    # Check if k6 is installed
    if ! command -v k6 &> /dev/null; then
        print_warn "k6 is not installed. Installing..."
        # Install k6 based on OS
        if [[ "$OSTYPE" == "linux-gnu"* ]]; then
            sudo gpg -k
            sudo gpg --no-default-keyring --keyring /usr/share/keyrings/k6-archive-keyring.gpg --keyserver hkp://keyserver.ubuntu.com:80 --recv-keys C5AD17C747E3415A3642D57D77C6C491D6AC1D68
            echo "deb [signed-by=/usr/share/keyrings/k6-archive-keyring.gpg] https://dl.k6.io/deb stable main" | sudo tee /etc/apt/sources.list.d/k6.list
            sudo apt-get update
            sudo apt-get install k6
        elif [[ "$OSTYPE" == "darwin"* ]]; then
            brew install k6
        else
            print_error "Please install k6 manually: https://k6.io/docs/getting-started/installation/"
            exit 1
        fi
    fi

    # Check if jq is installed
    if ! command -v jq &> /dev/null; then
        print_error "jq is not installed. Please install jq first."
        exit 1
    fi

    # Create report directory
    mkdir -p $REPORT_DIR

    print_info "✅ Prerequisites check passed"
}

# Function to run load test
run_load_test() {
    print_info "Running load test..."
    print_info "Base URL: $BASE_URL"
    print_info "Duration: $DURATION"
    print_info "Virtual Users: $VUS"

    # Create k6 test script
    cat > /tmp/searchx-load-test.js << 'EOF'
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Test configuration
export const options = {
  stages: [
    { duration: '1m', target: 20 }, // Ramp up
    { duration: '3m', target: 50 }, // Stay at 50 users
    { duration: '1m', target: 0 },  // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'], // 95% of requests should be below 500ms
    http_req_failed: ['rate<0.01'],   // Error rate should be below 1%
    errors: ['rate<0.01'],            // Custom error rate should be below 1%
  },
};

// Test data
const searchQueries = [
  'golang',
  'elasticsearch',
  'kubernetes',
  'docker',
  'microservices',
  'api',
  'database',
  'redis',
  'kafka',
  'search engine',
];

const endpoints = [
  '/api/v1/search',
  '/api/v1/search/suggest',
  '/api/v1/search/autocomplete',
  '/api/v1/content',
  '/api/v1/content/popular',
  '/api/v1/recommend',
];

export default function () {
  // Random search query
  const query = searchQueries[Math.floor(Math.random() * searchQueries.length)];
  
  // Test search endpoint
  const searchRes = http.get(`${__ENV.BASE_URL}/api/v1/search?q=${query}`);
  check(searchRes, {
    'search status is 200': (r) => r.status === 200,
    'search response time < 500ms': (r) => r.timings.duration < 500,
    'search has results': (r) => {
      try {
        const body = JSON.parse(r.body);
        return body.results && body.results.length > 0;
      } catch (e) {
        return false;
      }
    },
  }) || errorRate.add(1);

  // Test other endpoints
  const endpoint = endpoints[Math.floor(Math.random() * endpoints.length)];
  const res = http.get(`${__ENV.BASE_URL}${endpoint}`);
  check(res, {
    'status is 200': (r) => r.status === 200,
    'response time < 1000ms': (r) => r.timings.duration < 1000,
  }) || errorRate.add(1);

  sleep(1);
}

export function handleSummary(data) {
  return {
    'stdout': JSON.stringify(data, null, 2),
    [`${__ENV.REPORT_DIR}/load-test-summary.json`]: JSON.stringify(data, null, 2),
    [`${__ENV.REPORT_DIR}/load-test-summary.html`]: generateHTMLReport(data),
  };
}

function generateHTMLReport(data) {
  return `
<!DOCTYPE html>
<html>
<head>
    <title>SearchX Load Test Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .metric { margin: 20px 0; padding: 10px; background: #f5f5f5; }
        .metric h3 { margin: 0 0 10px 0; }
        .metric .value { font-size: 24px; font-weight: bold; }
        .passed { color: green; }
        .failed { color: red; }
    </style>
</head>
<body>
    <h1>SearchX Load Test Report</h1>
    <div class="metric">
        <h3>Total Requests</h3>
        <div class="value">${data.metrics.http_reqs.values.count}</div>
    </div>
    <div class="metric">
        <h3>Average Response Time</h3>
        <div class="value">${data.metrics.http_req_duration.values.avg.toFixed(2)}ms</div>
    </div>
    <div class="metric">
        <h3>95th Percentile Response Time</h3>
        <div class="value ${data.metrics.http_req_duration.values['p(95)'] < 500 ? 'passed' : 'failed'}">
            ${data.metrics.http_req_duration.values['p(95)'].toFixed(2)}ms
        </div>
    </div>
    <div class="metric">
        <h3>Error Rate</h3>
        <div class="value ${data.metrics.http_req_failed.values.rate < 0.01 ? 'passed' : 'failed'}">
            ${(data.metrics.http_req_failed.values.rate * 100).toFixed(2)}%
        </div>
    </div>
</body>
</html>
  `;
}
EOF

    # Run k6 test
    k6 run \
        -e BASE_URL=$BASE_URL \
        -e REPORT_DIR=$REPORT_DIR \
        --out json=$REPORT_DIR/load-test-results.json \
        /tmp/searchx-load-test.js

    print_info "✅ Load test completed"
    print_info "Reports saved to: $REPORT_DIR"
}

# Function to run stress test
run_stress_test() {
    print_info "Running stress test..."
    print_info "Base URL: $BASE_URL"

    # Create k6 stress test script
    cat > /tmp/searchx-stress-test.js << 'EOF'
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Test configuration - stress test with increasing load
export const options = {
  stages: [
    { duration: '2m', target: 100 },  // Ramp up to 100 users
    { duration: '5m', target: 100 },  // Stay at 100 users
    { duration: '2m', target: 200 },  // Ramp up to 200 users
    { duration: '5m', target: 200 },  // Stay at 200 users
    { duration: '2m', target: 300 },  // Ramp up to 300 users
    { duration: '5m', target: 300 },  // Stay at 300 users
    { duration: '2m', target: 0 },    // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<1000'], // 95% of requests should be below 1000ms
    http_req_failed: ['rate<0.05'],    // Error rate should be below 5%
    errors: ['rate<0.05'],             // Custom error rate should be below 5%
  },
};

// Test data
const searchQueries = [
  'golang',
  'elasticsearch',
  'kubernetes',
  'docker',
  'microservices',
];

export default function () {
  const query = searchQueries[Math.floor(Math.random() * searchQueries.length)];
  
  // Test search endpoint
  const searchRes = http.get(`${__ENV.BASE_URL}/api/v1/search?q=${query}`);
  check(searchRes, {
    'search status is 200': (r) => r.status === 200,
    'search response time < 1000ms': (r) => r.timings.duration < 1000,
  }) || errorRate.add(1);

  // Test health endpoint
  const healthRes = http.get(`${__ENV.BASE_URL}/health`);
  check(healthRes, {
    'health status is 200': (r) => r.status === 200,
  }) || errorRate.add(1);

  sleep(0.5);
}

export function handleSummary(data) {
  return {
    'stdout': JSON.stringify(data, null, 2),
    [`${__ENV.REPORT_DIR}/stress-test-summary.json`]: JSON.stringify(data, null, 2),
  };
}
EOF

    # Run k6 stress test
    k6 run \
        -e BASE_URL=$BASE_URL \
        -e REPORT_DIR=$REPORT_DIR \
        --out json=$REPORT_DIR/stress-test-results.json \
        /tmp/searchx-stress-test.js

    print_info "✅ Stress test completed"
}

# Function to run spike test
run_spike_test() {
    print_info "Running spike test..."
    print_info "Base URL: $BASE_URL"

    # Create k6 spike test script
    cat > /tmp/searchx-spike-test.js << 'EOF'
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Test configuration - spike test with sudden load increases
export const options = {
  stages: [
    { duration: '1m', target: 50 },   // Ramp up to 50 users
    { duration: '3m', target: 50 },   // Stay at 50 users
    { duration: '10s', target: 500 }, // Spike to 500 users
    { duration: '3m', target: 500 },  // Stay at 500 users
    { duration: '10s', target: 50 },  // Drop back to 50 users
    { duration: '3m', target: 50 },   // Stay at 50 users
    { duration: '1m', target: 0 },    // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<2000'], // 95% of requests should be below 2000ms
    http_req_failed: ['rate<0.10'],    // Error rate should be below 10%
    errors: ['rate<0.10'],             // Custom error rate should be below 10%
  },
};

export default function () {
  const query = 'test';
  
  // Test search endpoint
  const searchRes = http.get(`${__ENV.BASE_URL}/api/v1/search?q=${query}`);
  check(searchRes, {
    'search status is 200': (r) => r.status === 200,
    'search response time < 2000ms': (r) => r.timings.duration < 2000,
  }) || errorRate.add(1);

  sleep(1);
}

export function handleSummary(data) {
  return {
    'stdout': JSON.stringify(data, null, 2),
    [`${__ENV.REPORT_DIR}/spike-test-summary.json`]: JSON.stringify(data, null, 2),
  };
}
EOF

    # Run k6 spike test
    k6 run \
        -e BASE_URL=$BASE_URL \
        -e REPORT_DIR=$REPORT_DIR \
        --out json=$REPORT_DIR/spike-test-results.json \
        /tmp/searchx-spike-test.js

    print_info "✅ Spike test completed"
}

# Function to run soak test
run_soak_test() {
    print_info "Running soak test..."
    print_info "Base URL: $BASE_URL"
    print_info "Duration: 30 minutes"

    # Create k6 soak test script
    cat > /tmp/searchx-soak-test.js << 'EOF'
import http from 'k6/http';
import { check, sleep } from 'k6';
import { Rate } from 'k6/metrics';

// Custom metrics
const errorRate = new Rate('errors');

// Test configuration - soak test for extended period
export const options = {
  stages: [
    { duration: '5m', target: 100 },  // Ramp up to 100 users
    { duration: '30m', target: 100 }, // Stay at 100 users for 30 minutes
    { duration: '5m', target: 0 },    // Ramp down
  ],
  thresholds: {
    http_req_duration: ['p(95)<500'], // 95% of requests should be below 500ms
    http_req_failed: ['rate<0.01'],   // Error rate should be below 1%
    errors: ['rate<0.01'],            // Custom error rate should be below 1%
  },
};

export default function () {
  const queries = ['golang', 'search', 'api', 'database', 'cloud'];
  const query = queries[Math.floor(Math.random() * queries.length)];
  
  // Test search endpoint
  const searchRes = http.get(`${__ENV.BASE_URL}/api/v1/search?q=${query}`);
  check(searchRes, {
    'search status is 200': (r) => r.status === 200,
    'search response time < 500ms': (r) => r.timings.duration < 500,
  }) || errorRate.add(1);

  // Test content endpoint
  const contentRes = http.get(`${__ENV.BASE_URL}/api/v1/content`);
  check(contentRes, {
    'content status is 200': (r) => r.status === 200,
  }) || errorRate.add(1);

  sleep(2);
}

export function handleSummary(data) {
  return {
    'stdout': JSON.stringify(data, null, 2),
    [`${__ENV.REPORT_DIR}/soak-test-summary.json`]: JSON.stringify(data, null, 2),
  };
}
EOF

    # Run k6 soak test
    k6 run \
        -e BASE_URL=$BASE_URL \
        -e REPORT_DIR=$REPORT_DIR \
        --out json=$REPORT_DIR/soak-test-results.json \
        /tmp/searchx-soak-test.js

    print_info "✅ Soak test completed"
}

# Function to show help
show_help() {
    echo "SearchX Performance Test Script"
    echo ""
    echo "Usage: $0 [COMMAND] [OPTIONS]"
    echo ""
    echo "Commands:"
    echo "  load                Run load test (default)"
    echo "  stress              Run stress test"
    echo "  spike               Run spike test"
    echo "  soak                Run soak test (30 minutes)"
    echo "  all                 Run all tests"
    echo "  help                Show this help message"
    echo ""
    echo "Options:"
    echo "  --url URL           Base URL (default: http://localhost:8080)"
    echo "  --duration DUR      Test duration (default: 5m)"
    echo "  --vus NUM           Virtual users (default: 50)"
    echo "  --report-dir DIR    Report directory (default: ./performance-reports)"
    echo ""
    echo "Examples:"
    echo "  $0 load                          # Run load test"
    echo "  $0 stress --url http://api.searchx.com  # Run stress test against production"
    echo "  $0 all                           # Run all tests"
}

# Parse command line arguments
COMMAND="load"

while [[ $# -gt 0 ]]; do
    case $1 in
        load|stress|spike|soak|all|help)
            COMMAND="$1"
            shift
            ;;
        --url)
            BASE_URL="$2"
            shift 2
            ;;
        --duration)
            DURATION="$2"
            shift 2
            ;;
        --vus)
            VUS="$2"
            shift 2
            ;;
        --report-dir)
            REPORT_DIR="$2"
            shift 2
            ;;
        *)
            print_error "Unknown option: $1"
            exit 1
            ;;
    esac
done

# Execute command
case $COMMAND in
    load)
        check_prerequisites
        run_load_test
        ;;
    stress)
        check_prerequisites
        run_stress_test
        ;;
    spike)
        check_prerequisites
        run_spike_test
        ;;
    soak)
        check_prerequisites
        run_soak_test
        ;;
    all)
        check_prerequisites
        print_info "Running all performance tests..."
        run_load_test
        run_stress_test
        run_spike_test
        run_soak_test
        print_info "🎉 All performance tests completed!"
        ;;
    help|*)
        show_help
        ;;
esac