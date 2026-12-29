// Package catalogimport imports attributed demo data for local seed and explicit test imports.
package catalogimport

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"

	"ecommerce.local/base/internal/database"
	"ecommerce.local/base/internal/modules/catalog"
	"ecommerce.local/base/internal/modules/inventory"
	"ecommerce.local/base/internal/modules/users"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// LockID serializes catalog imports and demo seeding in PostgreSQL.
const LockID int64 = 725019028

type Image struct {
	File      string `json:"file"`
	ImageID   string `json:"image_id"`
	SourceURL string `json:"source_url"`
	SHA256    string `json:"sha256"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}
type Product struct {
	SKU          string  `json:"sku"`
	Name         string  `json:"name"`
	Description  string  `json:"description"`
	Category     string  `json:"category"`
	Price        int64   `json:"price_minor"`
	Stock        int64   `json:"stock"`
	PriceOrigin  string  `json:"price_origin"`
	StockOrigin  string  `json:"stock_origin"`
	SourceID     string  `json:"source_id"`
	SourceDomain string  `json:"source_domain"`
	Images       []Image `json:"images"`
}
type Manifest struct {
	Version           int                     `json:"version"`
	Source            string                  `json:"source"`
	License           string                  `json:"license"`
	SourceURL         string                  `json:"source_url"`
	MetadataShard     string                  `json:"metadata_shard"`
	MetadataSHA256    string                  `json:"metadata_sha256"`
	ImagesIndexSHA256 string                  `json:"images_index_sha256"`
	Categories        []catalog.CategoryInput `json:"categories"`
	Products          []Product               `json:"products"`
}
type Result struct {
	Apply      bool `json:"applied"`
	Categories int  `json:"categories_to_create"`
	Products   int  `json:"products_to_create"`
	Skipped    int  `json:"existing_skus_skipped"`
}

var filePattern = regexp.MustCompile(`^[a-f0-9]{24}\.jpg$`)
var hashPattern = regexp.MustCompile(`^[a-f0-9]{64}$`)
var idPattern = regexp.MustCompile(`^[A-Z0-9]{10}$`)
var slugPattern = regexp.MustCompile(`^demo-[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ValidateTarget rejects remote databases and connection overrides.
func ValidateTarget(environment, dsn, name string) error {
	u, err := url.Parse(dsn)
	if err != nil || u == nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.User == nil || u.Fragment != "" {
		return errors.New("TEST_DATABASE_URL must be a PostgreSQL URL")
	}
	if environment != "test" || !regexp.MustCompile(`^[a-z][a-z0-9_]*_test$`).MatchString(name) || u.Path != "/"+name || u.RawPath != "" {
		return errors.New("APP_ENV=test and --database matching a *_test database are required")
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || !ip.IsLoopback() {
		return errors.New("test database must use a loopback IP address")
	}
	if u.Port() == "" {
		return errors.New("explicit database port is required")
	}
	query, err := url.ParseQuery(u.RawQuery)
	if err != nil {
		return errors.New("invalid database query")
	}
	for key, values := range query {
		if len(values) != 1 || (key != "sslmode" && key != "connect_timeout" && key != "application_name") {
			return errors.New("unsupported database connection options")
		}
	}
	return nil
}
func Read(path string) (Manifest, error) {
	var m Manifest
	f, err := os.Open(path)
	if err != nil {
		return m, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() > 8<<20 {
		return m, errors.New("catalog file exceeds size limit or is not a regular file")
	}
	d := json.NewDecoder(io.LimitReader(f, 8<<20))
	d.DisallowUnknownFields()
	if d.Decode(&m) != nil {
		return m, errors.New("invalid catalog JSON")
	}
	var extra any
	if d.Decode(&extra) != io.EOF {
		return m, errors.New("unexpected trailing catalog data")
	}
	if err = m.Validate(); err != nil {
		return m, err
	}
	media := filepath.Join(filepath.Dir(filepath.Dir(path)), "media")
	abs, err := filepath.Abs(media)
	if err != nil {
		return m, err
	}
	real, err := filepath.EvalSymlinks(abs)
	if err != nil || real != abs {
		return m, errors.New("media directory must not contain symlinks")
	}
	for _, p := range m.Products {
		for _, im := range p.Images {
			target := filepath.Join(media, im.File)
			st, e := os.Lstat(target)
			if e != nil || !st.Mode().IsRegular() || st.Size() > 6000000 {
				return m, fmt.Errorf("missing or invalid media: %s", im.File)
			}
			data, e := os.ReadFile(target)
			if e != nil {
				return m, e
			}
			sum := sha256.Sum256(data)
			if hex.EncodeToString(sum[:]) != im.SHA256 || len(data) < 3 || string(data[:3]) != "\xff\xd8\xff" {
				return m, fmt.Errorf("media checksum or format mismatch: %s", im.File)
			}
		}
	}
	return m, nil
}
func (m Manifest) Validate() error {
	if m.Version != 1 || m.Source != "ABO" || m.License != "CC-BY-4.0" || m.SourceURL != "https://amazon-berkeley-objects.s3.amazonaws.com/index.html" || !hashPattern.MatchString(m.MetadataSHA256) || !hashPattern.MatchString(m.ImagesIndexSHA256) || m.MetadataShard != "listings_0.json.gz" {
		return errors.New("unsupported catalog provenance")
	}
	if len(m.Categories) < 1 || len(m.Categories) > 30 || len(m.Products) < 1 || len(m.Products) > 1000 {
		return errors.New("invalid catalog size")
	}
	cats, skus := map[string]bool{}, map[string]bool{}
	for _, c := range m.Categories {
		if cats[c.Slug] || !slugPattern.MatchString(c.Slug) || len(c.Slug) > 120 || strings.TrimSpace(c.Name) == "" || utf8.RuneCountInString(c.Name) > 120 {
			return errors.New("invalid or duplicate category")
		}
		cats[c.Slug] = true
	}
	for _, p := range m.Products {
		if !idPattern.MatchString(p.SourceID) || p.SourceDomain != "amazon.com" || p.SKU != "DEMO-ABO-"+p.SourceID || skus[p.SKU] || !cats[p.Category] || p.PriceOrigin != "synthetic-vnd" || p.StockOrigin != "synthetic" || p.Price < 1 || p.Price > catalog.MaxMoney || p.Stock < 0 || p.Stock > 10000 || strings.TrimSpace(p.Name) == "" || utf8.RuneCountInString(p.Name) > 200 || utf8.RuneCountInString(p.Description) > 10000 || len(p.Images) < 1 || len(p.Images) > 10 {
			return fmt.Errorf("invalid or duplicate product: %s", p.SKU)
		}
		skus[p.SKU] = true
		seen := map[string]bool{}
		for _, im := range p.Images {
			u, e := url.Parse(im.SourceURL)
			if !filePattern.MatchString(im.File) || !hashPattern.MatchString(im.SHA256) || im.ImageID == "" || seen[im.File] || im.Width < 1 || im.Height < 1 || e != nil || u.Scheme != "https" || u.Host != "amazon-berkeley-objects.s3.amazonaws.com" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || !strings.HasPrefix(u.Path, "/images/original/") {
				return errors.New("invalid media metadata")
			}
			seen[im.File] = true
		}
	}
	return nil
}
func ValidateImageBase(base string) error {
	u, e := url.Parse(base)
	if e != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || len(base) > 1800 {
		return errors.New("image base must be an absolute HTTP(S) URL without credentials or query")
	}
	return nil
}

// Run creates new SKUs only, preserving all existing products and stock.
func Run(ctx context.Context, db *gorm.DB, m Manifest, email, base string, apply bool) (Result, error) {
	result := Result{Apply: apply}
	if err := m.Validate(); err != nil {
		return Result{}, err
	}
	if err := ValidateImageBase(base); err != nil {
		return Result{}, err
	}
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := database.CheckReady(ctx, tx); err != nil {
			return err
		}
		if apply {
			if err := tx.Exec("SELECT pg_advisory_xact_lock(?)", LockID).Error; err != nil {
				return err
			}
		}
		var admin users.User
		q := tx.Table("users").Where("email=? AND deleted_at IS NULL", strings.ToLower(strings.TrimSpace(email)))
		if apply {
			q = q.Clauses(clause.Locking{Strength: "UPDATE"})
		}
		if err := q.Take(&admin).Error; err != nil || admin.RoleID != users.AdminRoleID || admin.Status != "Active" {
			return errors.New("an existing active admin email is required")
		}
		cats := map[string]string{}
		for _, c := range m.Categories {
			var row catalog.Category
			err := tx.Where("slug=?", c.Slug).Take(&row).Error
			if errors.Is(err, gorm.ErrRecordNotFound) {
				result.Categories++
				if apply {
					row, err = catalog.New(tx).SaveCategory(ctx, "", c)
					if err != nil {
						return err
					}
				}
			} else if err != nil {
				return err
			} else if row.DeletedAt != nil || row.Name != c.Name {
				return fmt.Errorf("category conflicts with existing data: %s", c.Slug)
			}
			cats[c.Slug] = row.ID
		}
		for index, p := range m.Products {
			var count int64
			if err := tx.Table("products").Where("sku=?", p.SKU).Count(&count).Error; err != nil {
				return err
			}
			if count > 0 {
				result.Skipped++
				continue
			}
			result.Products++
			if !apply {
				continue
			}
			input := catalog.ProductInput{SKU: p.SKU, Name: p.Name, Description: p.Description, PriceMinor: p.Price, OriginalPriceMinor: p.Price, Status: "Active", CategoryIDs: []string{cats[p.Category]}}
			// Apply a repeatable demo markdown to every fifth listing.
			if index%5 == 0 {
				input.OriginalPriceMinor = p.Price * 5 / 4
			}
			for i, im := range p.Images {
				input.Images = append(input.Images, catalog.ImageInput{URL: strings.TrimRight(base, "/") + "/" + im.File, Alt: p.Name, SortOrder: i})
			}
			product, err := catalog.New(tx).SaveProduct(ctx, "", input)
			if err != nil {
				return err
			}
			if p.Stock > 0 {
				if _, err := inventory.New(tx).Adjust(ctx, admin.ID, "import-stock-"+product.ID, inventory.Adjustment{ProductID: product.ID, Delta: p.Stock, Reason: "Catalog demo initial stock"}); err != nil {
					return err
				}
			}
		}
		return nil
	}, &sql.TxOptions{ReadOnly: !apply})
	if err != nil {
		return Result{}, err
	}
	return result, nil
}
