package main

import (
	"database/sql"
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

// CSV columns based on wisata2_rapih.csv
// 0: Timestamp
// 1: nama
// 2: slug
// 3: Kategori
// 4: categori_id
// 5: addres
// 6: Maps
// 7: Deskripsi
// 8: Fasilitas
// 9: tiket_price
// 10: jam_buka
// 11: Rute
// 12: Gambar
// 13: image
// 14: provinsi
// 15: fasilitas_clean
// 16: latitude
// 17: longitude (may have \r at end)

// Category-based Unsplash images - multiple images per category for variety
var categoryImages = map[string][]string{
	"museum": {
		"https://images.unsplash.com/photo-1554907984-15263bfd63bd?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1566127444979-b3d2b654e3d7?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1503152394-c571994fd383?w=800&h=500&fit=crop",
	},
	"pantai": {
		"https://images.unsplash.com/photo-1507525428034-b723cf961d3e?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1519046904884-53103b34b206?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1476673160081-cf065ac3b7cc?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1473116763249-2faaef81ccda?w=800&h=500&fit=crop",
	},
	"wisata sejarah & budaya": {
		"https://images.unsplash.com/photo-1596402184320-417e7178b2cd?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1555217851-6141535c7b91?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1584810359583-96fc3448beaa?w=800&h=500&fit=crop",
	},
	"taman": {
		"https://images.unsplash.com/photo-1585320806297-9794b3e4eeae?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1519331379826-f10be5486c6f?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1558618666-fcd25c85cd64?w=800&h=500&fit=crop",
	},
	"wisata alam": {
		"https://images.unsplash.com/photo-1433086966358-54859d0ed716?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1470071459604-3b5ec3a7fe05?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1441974231531-c6227db76b6e?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1469474968028-56623f02e42e?w=800&h=500&fit=crop",
	},
	"kuliner": {
		"https://images.unsplash.com/photo-1504674900247-0877df9cc836?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1555939594-58d7cb561ad1?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1567620905732-2d1ec7ab7445?w=800&h=500&fit=crop",
	},
	"candi": {
		"https://images.unsplash.com/photo-1518544801976-3e159e50e5bb?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1596402184320-417e7178b2cd?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1588668214407-6ea9a6d8c272?w=800&h=500&fit=crop",
	},
	"goa": {
		"https://images.unsplash.com/photo-1503656142023-618e7d1f435a?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1544735716-392fe2489ffa?w=800&h=500&fit=crop",
	},
	"default": {
		"https://images.unsplash.com/photo-1476514525535-07fb3b4ae5f1?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1488085061387-422e29b40080?w=800&h=500&fit=crop",
		"https://images.unsplash.com/photo-1469854523086-cc02fe5d8800?w=800&h=500&fit=crop",
	},
}

func getCategoryImage(kategori string, index int) string {
	key := strings.ToLower(strings.TrimSpace(kategori))
	images, ok := categoryImages[key]
	if !ok {
		images = categoryImages["default"]
	}
	return images[index%len(images)]
}

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL environment variable is not set. Please define it in .env file")
	}

	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("Connected to database successfully!")

	// Open CSV file
	file, err := os.Open("wisata2_rapih.csv")
	if err != nil {
		log.Fatal("Failed to open CSV file:", err)
	}
	defer file.Close()

	// Create CSV reader with semicolon delimiter
	reader := csv.NewReader(file)
	reader.Comma = ';'
	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1 // Allow variable number of fields

	// Read all records
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatal("Failed to read CSV:", err)
	}

	fmt.Printf("Found %d records (including header)\n", len(records))

	// Skip header row
	if len(records) < 2 {
		log.Fatal("CSV file has no data rows")
	}

	// Get category mappings
	categoryMap := getCategoryMap(db)
	fmt.Printf("Loaded %d categories\n", len(categoryMap))

	// Clear existing data
	fmt.Println("Clearing existing data...")
	db.Exec("DELETE FROM place_images")
	db.Exec("DELETE FROM places")

	successCount := 0
	errorCount := 0

	// Process each row (skip header)
	for i, record := range records[1:] {
		if len(record) < 18 {
			fmt.Printf("Row %d: Skipping - not enough columns (%d)\n", i+2, len(record))
			errorCount++
			continue
		}

		// Parse fields
		nama := strings.TrimSpace(record[1])
		slug := strings.TrimSpace(record[2])
		kategori := strings.TrimSpace(record[3])
		address := strings.TrimSpace(record[5])
		mapsEmbed := strings.TrimSpace(record[6])
		description := strings.TrimSpace(record[7])
		facilities := strings.TrimSpace(record[15]) // Use fasilitas_clean
		ticketPrice := strings.TrimSpace(record[9])
		openingHours := strings.TrimSpace(record[10])
		route := strings.TrimSpace(record[11])
		province := strings.TrimSpace(record[14])
		latStr := strings.TrimSpace(record[16])

		// Handle longitude - might be in various positions due to CSV parsing issues
		var longStr string
		if len(record) > 17 {
			longStr = strings.TrimSpace(strings.TrimRight(record[17], "\r\n"))
		}

		// Try to extract longitude from maps embed if missing
		lat, latErr := strconv.ParseFloat(latStr, 64)
		long, longErr := strconv.ParseFloat(longStr, 64)

		// If longitude failed to parse, try to extract from Google Maps embed
		if longErr != nil || long == 0 {
			long = extractLongFromMaps(mapsEmbed)
		}
		if latErr != nil || lat == 0 {
			lat = extractLatFromMaps(mapsEmbed)
		}

		// Get category ID
		categoryID := getCategoryID(kategori, categoryMap)

		// Skip if no valid name or slug
		if nama == "" || slug == "" {
			fmt.Printf("Row %d: Skipping - empty nama or slug\n", i+2)
			errorCount++
			continue
		}

		// Insert place
		var placeID int64
		err := db.QueryRow(`
			INSERT INTO places (nama, slug, category_id, address, maps_embed, description, 
				facilities, ticket_price, opening_hours, route, province, latitude, longitude, is_published)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, true)
			ON CONFLICT (slug) DO UPDATE SET
				nama = EXCLUDED.nama,
				category_id = EXCLUDED.category_id,
				address = EXCLUDED.address,
				maps_embed = EXCLUDED.maps_embed,
				description = EXCLUDED.description,
				facilities = EXCLUDED.facilities,
				ticket_price = EXCLUDED.ticket_price,
				opening_hours = EXCLUDED.opening_hours,
				route = EXCLUDED.route,
				province = EXCLUDED.province,
				latitude = EXCLUDED.latitude,
				longitude = EXCLUDED.longitude,
				updated_at = CURRENT_TIMESTAMP
			RETURNING id
		`, nama, slug, categoryID, nullString(address), nullString(mapsEmbed), nullString(description),
			nullString(facilities), nullString(ticketPrice), nullString(openingHours),
			nullString(route), province, lat, long).Scan(&placeID)

		if err != nil {
			fmt.Printf("Row %d: Error inserting place '%s': %v\n", i+2, nama, err)
			errorCount++
			continue
		}

		// Insert category-based Unsplash image instead of old Instagram URLs
		imageURL := getCategoryImage(kategori, i) // Use index for variety
		_, err = db.Exec(`
			INSERT INTO place_images (place_id, image_url, is_primary, sort_order)
			VALUES ($1, $2, true, 0)
			ON CONFLICT DO NOTHING
		`, placeID, imageURL)
		if err != nil {
			fmt.Printf("Row %d: Error inserting image for place '%s': %v\n", i+2, nama, err)
		}

		successCount++
		if successCount%100 == 0 {
			fmt.Printf("Processed %d places...\n", successCount)
		}
	}

	fmt.Printf("\n=== Seeding Complete ===\n")
	fmt.Printf("Success: %d\n", successCount)
	fmt.Printf("Errors: %d\n", errorCount)
}

func getCategoryMap(db *sql.DB) map[string]int64 {
	categoryMap := make(map[string]int64)

	rows, err := db.Query("SELECT id, name FROM categories")
	if err != nil {
		log.Printf("Error loading categories: %v", err)
		return categoryMap
	}
	defer rows.Close()

	for rows.Next() {
		var id int64
		var name string
		rows.Scan(&id, &name)
		categoryMap[strings.ToLower(name)] = id
	}

	return categoryMap
}

func getCategoryID(kategori string, categoryMap map[string]int64) *int64 {
	kategoriLower := strings.ToLower(strings.TrimSpace(kategori))

	// Direct match
	if id, ok := categoryMap[kategoriLower]; ok {
		return &id
	}

	// Partial match
	for name, id := range categoryMap {
		if strings.Contains(kategoriLower, name) || strings.Contains(name, kategoriLower) {
			return &id
		}
	}

	return nil
}

func parseImages(imageStr string) []string {
	if imageStr == "" {
		return nil
	}

	// Split by comma
	parts := strings.Split(imageStr, ",")
	var images []string

	for _, part := range parts {
		url := strings.TrimSpace(part)
		if url != "" && url != "None" && strings.HasPrefix(url, "http") {
			images = append(images, url)
		}
	}

	return images
}

func nullString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// extractLatFromMaps tries to extract latitude from Google Maps embed
func extractLatFromMaps(mapsEmbed string) float64 {
	// Look for pattern like: !3d-7.6159271945085365
	if idx := strings.Index(mapsEmbed, "!3d"); idx != -1 {
		start := idx + 3
		end := start
		for end < len(mapsEmbed) && (mapsEmbed[end] == '-' || mapsEmbed[end] == '.' || (mapsEmbed[end] >= '0' && mapsEmbed[end] <= '9')) {
			end++
		}
		if end > start {
			lat, err := strconv.ParseFloat(mapsEmbed[start:end], 64)
			if err == nil {
				return lat
			}
		}
	}
	return 0
}

// extractLongFromMaps tries to extract longitude from Google Maps embed
func extractLongFromMaps(mapsEmbed string) float64 {
	// Look for pattern like: !2d110.42214421477699
	if idx := strings.Index(mapsEmbed, "!2d"); idx != -1 {
		start := idx + 3
		end := start
		for end < len(mapsEmbed) && (mapsEmbed[end] == '-' || mapsEmbed[end] == '.' || (mapsEmbed[end] >= '0' && mapsEmbed[end] <= '9')) {
			end++
		}
		if end > start {
			long, err := strconv.ParseFloat(mapsEmbed[start:end], 64)
			if err == nil {
				return long
			}
		}
	}
	return 0
}
