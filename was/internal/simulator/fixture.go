// Package simulator exercises real API workflows using isolated test-owned records.
package simulator

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"ecommerce.local/base/internal/catalogimport"
	"ecommerce.local/base/internal/database"
	"ecommerce.local/base/internal/modules/catalog"
	"ecommerce.local/base/internal/modules/coupons"
	"ecommerce.local/base/internal/modules/inventory"
	"ecommerce.local/base/internal/modules/users"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type Account struct {
	ID        string `json:"id"`
	Email     string `json:"email"`
	Password  string `json:"password"`
	AddressID string `json:"address_id"`
	ProductID string `json:"product_id"`
}
type Product struct {
	ID  string `json:"id"`
	SKU string `json:"sku"`
}
type Fixture struct {
	Version        int       `json:"version"`
	RunID          string    `json:"run_id"`
	Database       string    `json:"database"`
	BaseURL        string    `json:"base_url"`
	Origin         string    `json:"origin"`
	CreatedAt      time.Time `json:"created_at"`
	Admin          Account   `json:"admin"`
	Buyers         []Account `json:"buyers"`
	Products       []Product `json:"products"`
	EmptyProductID string    `json:"empty_product_id"`
	Coupon         string    `json:"coupon"`
}

func Target(raw string) error {
	u, e := url.Parse(raw)
	if e != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") || u.Port() == "" {
		return errors.New("simulator URL must be an explicit local HTTP(S) origin with port")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port < 1 || port > 65535 {
		return errors.New("invalid simulator port")
	}
	ip := net.ParseIP(u.Hostname())
	if ip == nil || !ip.IsLoopback() {
		return errors.New("simulator accepts loopback IP addresses only")
	}
	return nil
}

// Origin is a header value, not an outbound destination; localhost matches the existing CORS defaults.
func Origin(raw string) error {
	u, e := url.Parse(raw)
	if e == nil && u != nil && u.Hostname() == "localhost" {
		clone := *u
		clone.Host = net.JoinHostPort("127.0.0.1", u.Port())
		return Target(clone.String())
	}
	return Target(raw)
}
func Guard(environment, dsn, name string) error {
	return catalogimport.ValidateTarget(environment, dsn, name)
}
func (f Fixture) Validate() error {
	if f.Version != 1 || !users.ValidID(f.RunID) || !strings.HasSuffix(f.Database, "_test") || len(f.Buyers) < 1 || len(f.Buyers) > 4 || len(f.Products) != len(f.Buyers)+1 || time.Since(f.CreatedAt) > 7*24*time.Hour || f.CreatedAt.After(time.Now().Add(time.Minute)) {
		return errors.New("invalid or expired simulator fixture")
	}
	if e := Target(f.BaseURL); e != nil {
		return e
	}
	if e := Origin(f.Origin); e != nil {
		return e
	}
	prefix := "SIM-" + strings.ToUpper(f.RunID) + "-"
	products := map[string]bool{}
	skus := map[string]bool{}
	for _, p := range f.Products {
		if !users.ValidID(p.ID) || products[p.ID] || skus[p.SKU] || !strings.HasPrefix(p.SKU, prefix) {
			return errors.New("fixture product ownership is invalid")
		}
		products[p.ID] = true
		skus[p.SKU] = true
	}
	if !products[f.EmptyProductID] || f.Coupon != prefix+"COUPON" {
		return errors.New("fixture marker is invalid")
	}
	accounts := map[string]bool{}
	ownedBuyerProducts := map[string]bool{}
	for i, a := range append([]Account{f.Admin}, f.Buyers...) {
		if !users.ValidID(a.ID) || accounts[a.ID] || !strings.HasSuffix(a.Email, "@sim.test") || !strings.Contains(a.Email, f.RunID) || !users.ValidPassword(a.Password) {
			return errors.New("invalid test account")
		}
		accounts[a.ID] = true
		if i > 0 && (ownedBuyerProducts[a.ProductID] || !users.ValidID(a.AddressID) || !products[a.ProductID] || a.ProductID == f.EmptyProductID) {
			return errors.New("invalid buyer resources")
		}
		if i > 0 {
			ownedBuyerProducts[a.ProductID] = true
		}
	}
	return nil
}
func Prepare(ctx context.Context, db *gorm.DB, name, base, origin string, count int) (Fixture, error) {
	f := Fixture{Version: 1, RunID: uuid.NewString(), Database: name, BaseURL: base, Origin: origin, CreatedAt: time.Now().UTC(), Buyers: []Account{}, Products: []Product{}}
	if count < 1 || count > 4 {
		return f, errors.New("simulator buyers must be between 1 and 4")
	}
	if e := Target(base); e != nil {
		return f, e
	}
	if e := Origin(origin); e != nil {
		return f, e
	}
	if e := database.CheckReady(ctx, db); e != nil {
		return f, e
	}
	var actual string
	if e := db.WithContext(ctx).Raw("SELECT current_database()").Scan(&actual).Error; e != nil || actual != name {
		return f, errors.New("simulator database does not match --database")
	}
	secret := make([]byte, 24)
	if _, e := rand.Read(secret); e != nil {
		return f, e
	}
	password := hex.EncodeToString(secret)
	hash, e := bcrypt.GenerateFromPassword([]byte(password), 12)
	if e != nil {
		return f, e
	}
	prefix := "SIM-" + strings.ToUpper(f.RunID) + "-"
	e = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		admin, err := users.Insert(tx, users.Input{Email: "sim-" + f.RunID + "-admin@sim.test", Name: "Simulation Admin", Role: "Admin", Status: "Active"}, string(hash))
		if err != nil {
			return err
		}
		f.Admin = Account{ID: admin.ID, Email: admin.Email, Password: password}
		category, err := catalog.New(tx).SaveCategory(ctx, "", catalog.CategoryInput{Name: "Simulation " + f.RunID, Slug: "sim-" + f.RunID})
		if err != nil {
			return err
		}
		for i := 0; i < count; i++ {
			product, err := catalog.New(tx).SaveProduct(ctx, "", catalog.ProductInput{SKU: prefix + string(rune('A'+i)), Name: "Simulation item " + string(rune('A'+i)), Description: "Isolated interaction simulator fixture", PriceMinor: 100000, OriginalPriceMinor: 100000, Status: "Active", CategoryIDs: []string{category.ID}})
			if err != nil {
				return err
			}
			if _, err = inventory.New(tx).Adjust(ctx, admin.ID, uuid.NewString(), inventory.Adjustment{ProductID: product.ID, Delta: 40, Reason: "Simulation initial stock"}); err != nil {
				return err
			}
			buyer, err := users.Insert(tx, users.Input{Email: "sim-" + f.RunID + "-" + string(rune('a'+i)) + "@sim.test", Name: "Simulation Buyer", Role: "Customer", Status: "Active"}, string(hash))
			if err != nil {
				return err
			}
			address, err := users.New(tx).SaveAddress(ctx, buyer.ID, "", users.AddressInput{Recipient: "Simulation Buyer", Phone: "0901234567", Address: "Isolated simulator address", IsDefault: true})
			if err != nil {
				return err
			}
			f.Buyers = append(f.Buyers, Account{ID: buyer.ID, Email: buyer.Email, Password: password, AddressID: address.ID, ProductID: product.ID})
			f.Products = append(f.Products, Product{product.ID, product.SKU})
		}
		empty, err := catalog.New(tx).SaveProduct(ctx, "", catalog.ProductInput{SKU: prefix + "EMPTY", Name: "Simulation out of stock", PriceMinor: 100000, OriginalPriceMinor: 100000, Status: "Active"})
		if err != nil {
			return err
		}
		f.EmptyProductID = empty.ID
		f.Products = append(f.Products, Product{empty.ID, empty.SKU})
		f.Coupon = prefix + "COUPON"
		_, err = coupons.New(tx).Save(ctx, admin.ID, "", coupons.Input{Code: f.Coupon, Kind: "Fixed", Value: 1000, MinimumMinor: 1, ExpiresAt: f.CreatedAt.Add(7 * 24 * time.Hour), UsageLimit: 100000, Enabled: true})
		return err
	})
	return f, e
}
func ReadFixture(path string) (Fixture, error) {
	var f Fixture
	st, e := os.Lstat(path)
	if e != nil || !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > 1<<20 {
		return f, errors.New("fixture must be a private regular file (0600), at most 1 MiB")
	}
	file, e := os.Open(path)
	if e != nil {
		return f, errors.New("cannot read simulator fixture")
	}
	defer file.Close()
	decoder := json.NewDecoder(io.LimitReader(file, 1<<20))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&f) != nil {
		return f, errors.New("invalid simulator fixture JSON")
	}
	if decoder.Decode(new(any)) != io.EOF {
		return f, errors.New("invalid trailing fixture data")
	}
	return f, f.Validate()
}
