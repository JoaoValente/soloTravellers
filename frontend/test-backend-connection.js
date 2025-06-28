// Test script to verify backend connection
// Run this in the browser console

// Test 1: Health check
fetch('http://localhost:8080/health')
  .then(response => response.json())
  .then(data => console.log('✅ Health check:', data))
  .catch(error => console.error('❌ Health check failed:', error));

// Test 2: Get destinations
fetch('http://localhost:8080/api/v1/discover/destinations')
  .then(response => response.json())
  .then(data => console.log('✅ Destinations:', data))
  .catch(error => console.error('❌ Destinations failed:', error));

// Test 3: Generate itinerary
fetch('http://localhost:8080/api/v1/ai/generate-itinerary', {
  method: 'POST',
  headers: {
    'Content-Type': 'application/json',
    'X-User-ID': 'mock-user-12345'
  },
  body: JSON.stringify({
    destination: 'Paris',
    duration: 3,
    budget: 'mid-range',
    interests: ['Museums', 'Food']
  })
})
.then(response => response.json())
.then(data => console.log('✅ AI Itinerary:', data))
.catch(error => console.error('❌ AI Itinerary failed:', error));

// Test 4: Get user profile
fetch('http://localhost:8080/api/v1/users/profile', {
  headers: {
    'X-User-ID': 'mock-user-12345'
  }
})
.then(response => response.json())
.then(data => console.log('✅ User Profile:', data))
.catch(error => console.error('❌ User Profile failed:', error));

console.log('🧪 Running backend connectivity tests...');
