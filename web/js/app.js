/**
 * NYARI TEMPAT - Main JavaScript
 * Handles geolocation, API calls, and page rendering
 */

const API_BASE = '/api/v1';
const DEFAULT_COORDS = { lat: -7.797068, lng: 110.370529 }; // Yogyakarta center

// App State
const state = {
  userLocation: null,
  locationEnabled: false,
  categories: [],
  nearbyPlaces: [],
  allPlaces: [],
  currentPage: 1,
  isLoading: false
};

// ============ GEOLOCATION ============

async function requestLocation() {
  return new Promise((resolve, reject) => {
    if (!navigator.geolocation) {
      reject(new Error('Geolocation not supported'));
      return;
    }

    navigator.geolocation.getCurrentPosition(
      (position) => {
        const coords = {
          lat: position.coords.latitude,
          lng: position.coords.longitude
        };
        state.userLocation = coords;
        state.locationEnabled = true;
        localStorage.setItem('userLocation', JSON.stringify(coords));
        localStorage.setItem('locationTimestamp', Date.now().toString());
        resolve(coords);
      },
      (error) => {
        console.warn('Geolocation error:', error.message);
        reject(error);
      },
      {
        enableHighAccuracy: true,
        timeout: 10000,
        maximumAge: 300000 // 5 minutes cache
      }
    );
  });
}

function getStoredLocation() {
  const stored = localStorage.getItem('userLocation');
  const timestamp = localStorage.getItem('locationTimestamp');

  if (stored && timestamp) {
    const age = Date.now() - parseInt(timestamp);
    // Use cached location if less than 30 minutes old
    if (age < 1800000) {
      return JSON.parse(stored);
    }
  }
  return null;
}

async function initLocation() {
  // Check for stored location first
  const stored = getStoredLocation();
  if (stored) {
    state.userLocation = stored;
    state.locationEnabled = true;
    updateLocationBanner(true);
    return stored;
  }

  // Try to get fresh location
  try {
    const coords = await requestLocation();
    updateLocationBanner(true);
    return coords;
  } catch (error) {
    updateLocationBanner(false);
    return null;
  }
}

function updateLocationBanner(enabled) {
  const banner = document.getElementById('locationBanner');
  if (!banner) return;

  if (enabled && state.userLocation) {
    banner.innerHTML = `
      <div class="location-info">
        <div class="location-icon">📍</div>
        <div class="location-text">
          <h4>Lokasi Aktif</h4>
          <p>Menampilkan tempat terdekat dari lokasimu</p>
        </div>
      </div>
      <span class="btn btn-secondary" style="cursor: default;">✓ Lokasi Aktif</span>
    `;
    banner.style.borderColor = 'rgba(16, 185, 129, 0.3)';
  } else {
    banner.innerHTML = `
      <div class="location-info">
        <div class="location-icon">📍</div>
        <div class="location-text">
          <h4>Aktifkan Lokasi</h4>
          <p>Izinkan akses lokasi untuk melihat tempat terdekat</p>
        </div>
      </div>
      <button class="btn-enable" onclick="handleEnableLocation()">Aktifkan Lokasi</button>
    `;
  }
}

async function handleEnableLocation() {
  const btn = document.querySelector('.btn-enable');
  if (btn) {
    btn.textContent = 'Mengakses...';
    btn.disabled = true;
  }

  try {
    await requestLocation();
    updateLocationBanner(true);
    // Reload nearby places
    await loadNearbyPlaces();
  } catch (error) {
    alert('Tidak dapat mengakses lokasi. Pastikan izin lokasi diaktifkan di browser.');
    updateLocationBanner(false);
  }
}

// ============ API CALLS ============

async function fetchAPI(endpoint) {
  try {
    const response = await fetch(`${API_BASE}${endpoint}`);
    if (!response.ok) throw new Error(`HTTP ${response.status}`);
    return await response.json();
  } catch (error) {
    console.error('API Error:', error);
    throw error;
  }
}

async function getCategories() {
  const data = await fetchAPI('/categories');
  state.categories = data.data || [];
  return state.categories;
}

async function getPlaces(page = 1, limit = 12) {
  const data = await fetchAPI(`/places?page=${page}&limit=${limit}`);
  return data;
}

async function getNearbyPlaces(lat, lng, radius = 20, limit = 5) {
  const data = await fetchAPI(`/places/nearby?lat=${lat}&long=${lng}&radius=${radius}`);
  return data.data || [];
}

async function searchPlaces(query, category = '', page = 1, limit = 20) {
  let endpoint = `/places/search?page=${page}&limit=${limit}`;
  if (query) endpoint += `&q=${encodeURIComponent(query)}`;
  if (category) endpoint += `&category=${encodeURIComponent(category)}`;
  return await fetchAPI(endpoint);
}

async function getPlaceDetail(slug) {
  return await fetchAPI(`/places/${slug}`);
}

// ============ RENDER FUNCTIONS ============

// Category-based placeholder images from Unsplash
const CATEGORY_IMAGES = {
  'museum': 'https://images.unsplash.com/photo-1554907984-15263bfd63bd?w=400&h=250&fit=crop',
  'pantai': 'https://images.unsplash.com/photo-1507525428034-b723cf961d3e?w=400&h=250&fit=crop',
  'wisata-sejarah-budaya': 'https://images.unsplash.com/photo-1596402184320-417e7178b2cd?w=400&h=250&fit=crop',
  'wisata sejarah & budaya': 'https://images.unsplash.com/photo-1596402184320-417e7178b2cd?w=400&h=250&fit=crop',
  'taman': 'https://images.unsplash.com/photo-1585320806297-9794b3e4eeae?w=400&h=250&fit=crop',
  'wisata-alam': 'https://images.unsplash.com/photo-1433086966358-54859d0ed716?w=400&h=250&fit=crop',
  'wisata alam': 'https://images.unsplash.com/photo-1433086966358-54859d0ed716?w=400&h=250&fit=crop',
  'kuliner': 'https://images.unsplash.com/photo-1504674900247-0877df9cc836?w=400&h=250&fit=crop',
  'candi': 'https://images.unsplash.com/photo-1518544801976-3e159e50e5bb?w=400&h=250&fit=crop',
  'goa': 'https://images.unsplash.com/photo-1503656142023-618e7d1f435a?w=400&h=250&fit=crop',
  'default': 'https://images.unsplash.com/photo-1476514525535-07fb3b4ae5f1?w=400&h=250&fit=crop'
};

function getPlaceholderImage(category) {
  if (!category) return CATEGORY_IMAGES.default;
  const key = category.toLowerCase();
  return CATEGORY_IMAGES[key] || CATEGORY_IMAGES.default;
}

function renderPlaceCard(place, showDistance = false) {
  const placeholder = getPlaceholderImage(place.category);
  // Use image_url from database if available, otherwise use category placeholder
  const imageUrl = place.image_url || placeholder;
  const distance = showDistance && place.distance ? `${place.distance.toFixed(1)} km` : '';

  return `
    <article class="place-card" onclick="navigateToDetail('${place.slug}')">
      <div class="card-image">
        <img src="${imageUrl}" alt="${place.nama}" loading="lazy" onerror="this.src='${placeholder}'">
        ${place.category ? `<span class="category-badge">${place.category}</span>` : ''}
        ${distance ? `<span class="distance-badge">${distance}</span>` : ''}
      </div>
      <div class="card-content">
        <h3>${place.nama}</h3>
        <div class="card-meta">
          <span>📍 ${place.province || 'Yogyakarta'}</span>
        </div>
      </div>
    </article>
  `;
}

function renderCategoryCard(category) {
  const icons = {
    'museum': '🏛️',
    'pantai': '🏖️',
    'wisata-sejarah-budaya': '🏯',
    'taman': '🌳',
    'wisata-alam': '🏞️',
    'kuliner': '🍜',
    'candi': '🛕',
    'goa': '🕳️'
  };
  const icon = icons[category.slug] || '📍';

  return `
    <div class="category-card" onclick="navigateToCategory('${category.slug}')">
      <div class="icon">${icon}</div>
      <h4>${category.name}</h4>
    </div>
  `;
}

function renderSkeleton(count = 3) {
  return Array(count).fill(`
    <div class="place-card">
      <div class="card-image skeleton" style="aspect-ratio: 16/10;"></div>
      <div class="card-content">
        <div class="skeleton" style="height: 24px; width: 80%; margin-bottom: 12px;"></div>
        <div class="skeleton" style="height: 16px; width: 50%;"></div>
      </div>
    </div>
  `).join('');
}

function renderEmptyState(message = 'Tidak ada data') {
  return `
    <div class="empty-state">
      <div class="icon">🔍</div>
      <h3>Oops!</h3>
      <p>${message}</p>
    </div>
  `;
}

// ============ HOME PAGE ============

async function initHomePage() {
  // Load categories
  await loadCategories();

  // Init location and load nearby
  await initLocation();
  await loadNearbyPlaces();

  // Load all places
  await loadAllPlaces();
}

async function loadCategories() {
  const container = document.getElementById('categoriesGrid');
  if (!container) return;

  try {
    const categories = await getCategories();
    container.innerHTML = categories.map(renderCategoryCard).join('');
  } catch (error) {
    container.innerHTML = '<p class="text-center">Gagal memuat kategori</p>';
  }
}

async function loadNearbyPlaces() {
  const container = document.getElementById('nearbyPlacesGrid');
  const section = document.getElementById('nearbySection');
  if (!container) return;

  container.innerHTML = renderSkeleton(3);

  try {
    const coords = state.userLocation || DEFAULT_COORDS;
    const places = await getNearbyPlaces(coords.lat, coords.lng, 30, 5);

    if (places.length > 0) {
      section?.classList.remove('hidden');
      container.innerHTML = places.map(p => renderPlaceCard(p, true)).join('');
      state.nearbyPlaces = places;
    } else {
      container.innerHTML = renderEmptyState('Tidak ada tempat terdekat dalam radius 30km');
    }
  } catch (error) {
    container.innerHTML = renderEmptyState('Gagal memuat tempat terdekat');
  }
}

async function loadAllPlaces() {
  const container = document.getElementById('allPlacesGrid');
  if (!container) return;

  container.innerHTML = renderSkeleton(6);

  try {
    const data = await getPlaces(1, 12);
    const places = data.data || [];

    if (places.length > 0) {
      container.innerHTML = places.map(p => renderPlaceCard(p)).join('');
      state.allPlaces = places;

      // Update pagination info
      const meta = data.meta;
      if (meta && meta.total_pages > 1) {
        container.insertAdjacentHTML('afterend', `
          <div class="text-center mt-8">
            <button class="btn btn-secondary" onclick="loadMorePlaces()">
              Muat Lebih Banyak (${meta.page}/${meta.total_pages})
            </button>
          </div>
        `);
      }
    } else {
      container.innerHTML = renderEmptyState('Tidak ada tempat tersedia');
    }
  } catch (error) {
    container.innerHTML = renderEmptyState('Gagal memuat daftar tempat');
  }
}

async function loadMorePlaces() {
  state.currentPage++;
  const container = document.getElementById('allPlacesGrid');

  try {
    const data = await getPlaces(state.currentPage, 12);
    const places = data.data || [];

    places.forEach(place => {
      container.insertAdjacentHTML('beforeend', renderPlaceCard(place));
    });
  } catch (error) {
    console.error('Failed to load more places:', error);
  }
}

// ============ DETAIL PAGE ============

async function initDetailPage() {
  const urlParams = new URLSearchParams(window.location.search);
  const slug = urlParams.get('slug');

  if (!slug) {
    window.location.href = '/';
    return;
  }

  await loadPlaceDetail(slug);
}

async function loadPlaceDetail(slug) {
  const container = document.getElementById('detailContent');
  if (!container) return;

  try {
    const response = await getPlaceDetail(slug);
    const place = response.data;
    const nearbyPlaces = response.nearby_places || [];
    const relatedPlaces = response.related_places || [];

    renderDetail(place, nearbyPlaces, relatedPlaces);
  } catch (error) {
    container.innerHTML = renderEmptyState('Tempat tidak ditemukan');
  }
}

function renderDetail(place, nearbyPlaces, relatedPlaces) {
  // Update page title
  document.title = `${place.nama} - Nyari Tempat`;

  // Render main image - use image from database or category placeholder
  const imageContainer = document.getElementById('detailImage');
  if (imageContainer) {
    const categoryName = place.category?.name || '';
    const placeholder = getPlaceholderImage(categoryName).replace('w=400&h=250', 'w=1200&h=400');
    // Use image from database if available
    const dbImage = place.images?.[0]?.image_url;
    const imageUrl = dbImage ? dbImage.replace('w=800&h=500', 'w=1200&h=400') : placeholder;
    imageContainer.innerHTML = `
      <img src="${imageUrl}" alt="${place.nama}" onerror="this.src='${placeholder}'">
      <button class="back-btn" onclick="history.back()">←</button>
    `;
  }

  // Render main content
  const mainContent = document.getElementById('detailMain');
  if (mainContent) {
    const facilities = place.facilities?.split(',').map(f => f.trim()).filter(f => f) || [];

    mainContent.innerHTML = `
      <h1>${place.nama}</h1>
      <div class="meta-row">
        ${place.category?.name ? `<span class="meta-item"><span class="icon">🏷️</span> ${place.category.name}</span>` : ''}
        <span class="meta-item"><span class="icon">📍</span> ${place.province || 'Yogyakarta'}</span>
      </div>
      
      ${place.description ? `
        <div class="detail-section">
          <h3><span class="icon">📖</span> Deskripsi</h3>
          <p>${place.description.replace(/\n/g, '<br>')}</p>
        </div>
      ` : ''}
      
      ${facilities.length > 0 ? `
        <div class="detail-section">
          <h3><span class="icon">🎯</span> Fasilitas</h3>
          <div class="facilities-list">
            ${facilities.map(f => `<span class="facility-tag">${f}</span>`).join('')}
          </div>
        </div>
      ` : ''}
      
      ${place.route ? `
        <div class="detail-section">
          <h3><span class="icon">🗺️</span> Rute & Petunjuk Arah</h3>
          <p>${place.route.replace(/\n/g, '<br>')}</p>
        </div>
      ` : ''}
    `;
  }

  // Render sidebar
  const sidebar = document.getElementById('detailSidebar');
  if (sidebar) {
    sidebar.innerHTML = `
      <div class="sidebar-card">
        <h4>Informasi</h4>
        ${place.address ? `
          <div class="info-row">
            <span class="icon">📍</span>
            <div class="info-content">
              <h5>Alamat</h5>
              <p>${place.address}</p>
            </div>
          </div>
        ` : ''}
        ${place.ticket_price ? `
          <div class="info-row">
            <span class="icon">🎫</span>
            <div class="info-content">
              <h5>Harga Tiket</h5>
              <p>${place.ticket_price}</p>
            </div>
          </div>
        ` : ''}
        ${place.opening_hours ? `
          <div class="info-row">
            <span class="icon">🕐</span>
            <div class="info-content">
              <h5>Jam Buka</h5>
              <p>${place.opening_hours.replace(/\n/g, '<br>')}</p>
            </div>
          </div>
        ` : ''}
      </div>
      
      ${place.maps_embed ? `
        <div class="sidebar-card">
          <h4>Lokasi</h4>
          <div class="maps-embed">${place.maps_embed}</div>
        </div>
      ` : ''}
    `;
  }

  // Render nearby places
  const nearbyContainer = document.getElementById('nearbyPlacesDetail');
  if (nearbyContainer && nearbyPlaces.length > 0) {
    nearbyContainer.innerHTML = nearbyPlaces.map(p => renderPlaceCard(p, true)).join('');
  }

  // Render related places
  const relatedContainer = document.getElementById('relatedPlaces');
  if (relatedContainer && relatedPlaces.length > 0) {
    relatedContainer.innerHTML = relatedPlaces.map(p => renderPlaceCard(p)).join('');
  }
}

// ============ CATEGORY PAGE ============

async function initCategoryPage() {
  const urlParams = new URLSearchParams(window.location.search);
  const category = urlParams.get('cat');

  if (!category) {
    window.location.href = '/';
    return;
  }

  document.getElementById('categoryTitle').textContent = formatCategoryName(category);
  document.title = `${formatCategoryName(category)} - Nyari Tempat`;

  await loadCategoryPlaces(category);
}

function formatCategoryName(slug) {
  const names = {
    'museum': 'Museum',
    'pantai': 'Pantai',
    'wisata-sejarah-budaya': 'Wisata Sejarah & Budaya',
    'taman': 'Taman',
    'wisata-alam': 'Wisata Alam',
    'kuliner': 'Kuliner',
    'candi': 'Candi',
    'goa': 'Goa'
  };
  return names[slug] || slug;
}

async function loadCategoryPlaces(category) {
  const container = document.getElementById('categoryPlacesGrid');
  if (!container) return;

  container.innerHTML = renderSkeleton(6);

  try {
    const data = await searchPlaces('', category, 1, 50);
    const places = data.data || [];

    if (places.length > 0) {
      container.innerHTML = places.map(p => renderPlaceCard(p)).join('');
    } else {
      container.innerHTML = renderEmptyState('Tidak ada tempat dalam kategori ini');
    }
  } catch (error) {
    container.innerHTML = renderEmptyState('Gagal memuat data');
  }
}

// ============ NEARBY PAGE ============

async function initNearbyPage() {
  await initLocation();
  await loadNearbyPagePlaces();
}

async function loadNearbyPagePlaces() {
  const container = document.getElementById('nearbyPageGrid');
  if (!container) return;

  container.innerHTML = renderSkeleton(6);

  try {
    const coords = state.userLocation || DEFAULT_COORDS;
    const places = await getNearbyPlaces(coords.lat, coords.lng, 50, 30);

    if (places.length > 0) {
      container.innerHTML = places.map(p => renderPlaceCard(p, true)).join('');
    } else {
      container.innerHTML = renderEmptyState('Tidak ada tempat terdekat ditemukan');
    }
  } catch (error) {
    container.innerHTML = renderEmptyState('Gagal memuat tempat terdekat');
  }
}

// ============ NAVIGATION ============

function navigateToDetail(slug) {
  window.location.href = `/detail.html?slug=${slug}`;
}

function navigateToCategory(category) {
  window.location.href = `/category.html?cat=${category}`;
}

function navigateToNearby() {
  window.location.href = '/nearby.html';
}

// ============ SEARCH ============

function handleSearch(event) {
  event.preventDefault();
  const input = document.getElementById('searchInput');
  const query = input?.value?.trim();

  if (query) {
    window.location.href = `/category.html?q=${encodeURIComponent(query)}`;
  }
}

// ============ INIT ============

document.addEventListener('DOMContentLoaded', () => {
  const page = document.body.dataset.page;

  switch (page) {
    case 'home':
      initHomePage();
      break;
    case 'detail':
      initDetailPage();
      break;
    case 'category':
      initCategoryPage();
      break;
    case 'nearby':
      initNearbyPage();
      break;
  }
});
