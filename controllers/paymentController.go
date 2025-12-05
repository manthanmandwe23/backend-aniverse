package controllers

import (
	// "bytes"
	"bytes"
	"log"

	// "context"
	// "encoding/base64"
	"encoding/json"
	"fmt"
	"io"

	// "log"
	"net/http"
	"os"
	"strconv"
	"strings"

	// "strconv"
	"time"

	// "animecommunityproject/models"
	"animecommunityproject/utils"

	"github.com/gorilla/mux"
	// "github.com/razorpay/razorpay-go"
	"github.com/skip2/go-qrcode"
	// "go.mongodb.org/mongo-driver/bson"
	// "go.mongodb.org/mongo-driver/bson/primitive"
)

// Timeout for external calls
// const razorTimeout = 15 * time.Second

// CreatePaymentLink creates a Razorpay Link and saves a minimal Payment record.
// POST /api/payments/razorpay/create-link
// Body JSON: {"amount":19900,"currency":"INR","description":"Buy premium","customer":{"name":"Test","email":"t@test.com"}}
// func CreatePaymentLink(w http.ResponseWriter, r *http.Request) {
// var req struct {
// Amount      int64                  `json:"amount"`
// Currency    string                 `json:"currency"`
// Description string                 `json:"description"`
// Customer    map[string]interface{} `json:"customer"`
// }
// if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
// utils.SendErr(w, http.StatusBadRequest, "invalid request body")
// return
// }
// if req.Amount <= 0 {
// utils.SendErr(w, http.StatusBadRequest, "amount required (in paisa)")
// return
// }
// if req.Currency == "" {
// req.Currency = "INR"
// }
//
// key := os.Getenv("RAZORPAY_KEY_ID")
// secret := os.Getenv("RAZORPAY_KEY_SECRET")
// if key == "" || secret == "" {
// utils.SendErr(w, http.StatusInternalServerError, "razorpay keys not configured")
// return
// }
//
// Build request payload for Razorpay Links API
// payload := map[string]interface{}{
// "amount":       req.Amount,
// "currency":     req.Currency,
// "description":  req.Description,
// "expire_by":    time.Now().Add(72 * time.Hour).Unix(),
// "reference_id": fmt.Sprintf("lnk_%d", time.Now().Unix()),
// "callback_method": "get",
// }
// if len(req.Customer) > 0 {
// payload["customer"] = req.Customer
// }
//
// b, _ := json.Marshal(payload)
// apiURL := "https://api.razorpay.com/v1/payment_links"
//
//
// httpReq, err := http.NewRequest("POST", apiURL, bytes.NewReader(b))
// if err != nil {
// utils.SendErr(w, http.StatusInternalServerError, "failed to build request")
// return
// }
// httpReq.Header.Set("Content-Type", "application/json")
// httpReq.SetBasicAuth(key, secret)
//
// client := &http.Client{Timeout: razorTimeout}
// resp, err := client.Do(httpReq)
// if err != nil {
// utils.SendErr(w, http.StatusInternalServerError, "razorpay request failed")
// return
// }
// defer resp.Body.Close()
// bodyBytes, _ := io.ReadAll(resp.Body)
//
// if resp.StatusCode >= 400 {
// utils.SendErr(w, http.StatusInternalServerError, "razorpay error: "+string(bodyBytes))
// return
// }
//
// var rmap map[string]interface{}
// if err := json.Unmarshal(bodyBytes, &rmap); err != nil {
// utils.SendErr(w, http.StatusInternalServerError, "invalid razorpay response")
// return
// }
//
// shortURL, _ := rmap["short_url"].(string)
// linkID, _ := rmap["id"].(string)
//
// Save minimal Payment doc for demo (reuse your Payment model)
// now := time.Now()
// pay := models.Payment{
// ID:              primitive.NewObjectID(),
// RazorpayOrderID: linkID,     // store link id here
// RazorpayPaymentID: "",
// Amount:          req.Amount,
// Currency:        req.Currency,
// Status:          "created",
// CreatedAt:       now,
// }
// ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
// defer cancel()
// if Payment != nil {
// if _, err := Payment.InsertOne(ctx, pay); err != nil {
// non-fatal
// }
// }
//
// utils.SendSuccess(w, "link created", map[string]interface{}{
// "short_url": shortURL,
// "link_id":   linkID,
// "raw":       rmap,
// })
//

// type rpLinkResp struct {
	// ID       string `json:"id"`
	// ShortURL string `json:"short_url"`
	// Status   string `json:"status"`
// }

// func CreatePaymentLink(w http.ResponseWriter, r *http.Request) {
	// var in struct {
		// Plan  string `json:"plan"`  // "monthly" | "yearly"
		// Name  string `json:"name"`  // optional
		// Email string `json:"email"` // optional
	// }
	// if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		// utils.SendErr(w, http.StatusBadRequest, "invalid payload")
		// return
	// }
	// plan := strings.ToLower(strings.TrimSpace(in.Plan))
	// if plan != "yearly" {
		// plan = "monthly"
	// }
// 
	// rupees := 199
	// if plan == "yearly" {
		// rupees = 1499
	// }
	// amountPaise := rupees * 100
// 
	// key := os.Getenv("RAZORPAY_KEY_ID")
	// secret := os.Getenv("RAZORPAY_KEY_SECRET")
	// if key == "" || secret == "" {
		// utils.SendErr(w, http.StatusInternalServerError, "razorpay keys missing")
		// return
	// }
// 
	// Build a minimal payload Razorpay likes consistently
	// payload := map[string]interface{}{
		// "amount":      amountPaise, // integer paise
		// "currency":    "INR",
		// "description": fmt.Sprintf("Animeverse %s subscription", strings.Title(plan)),
		// "reference_id": fmt.Sprintf("aniverse-%s-%d",
			// plan, time.Now().Unix()), // good for idempotency/debug
		// You can add "callback_url" and "callback_method" later if needed
	// }
// 
	// Only include customer if provided (empty customer sometimes triggers 500)
	// c := map[string]string{}
	// if strings.TrimSpace(in.Name) != "" {
		// c["name"] = in.Name
	// }
	// if strings.TrimSpace(in.Email) != "" {
		// c["email"] = in.Email
	// }
	// if len(c) > 0 {
		// payload["customer"] = c
	// }
// 
	// body, _ := json.Marshal(payload)
// 
	// reqHTTP, _ := http.NewRequest("POST", "https://api.razorpay.com/v1/payment_links", bytes.NewReader(body))
	// reqHTTP.Header.Set("Content-Type", "application/json")
	// Safer than building Basic header by hand
	// reqHTTP.SetBasicAuth(key, secret)
// 
	// client := &http.Client{Timeout: 15 * time.Second}
	// res, err := client.Do(reqHTTP)
	// if err != nil {
		// utils.SendErr(w, http.StatusBadGateway, "razorpay unreachable")
		// return
	// }
	// defer res.Body.Close()
// 
	// resBody, _ := io.ReadAll(res.Body)
	// if res.StatusCode >= 400 {
		// Bubble up Razorpay’s exact error for debugging
		// utils.SendErr(w, http.StatusBadRequest, fmt.Sprintf("razorpay error (%d): %s", res.StatusCode, string(resBody)))
		// return
	// }
// 
	// var out rpLinkResp
	// if err := json.Unmarshal(resBody, &out); err != nil {
		// utils.SendErr(w, http.StatusBadGateway, "invalid razorpay response")
		// return
	// }
// 
	// 
	// 
	// expiry := time.Now()
// if plan == "yearly" {
    // expiry = expiry.Add(365 * 24 * time.Hour)
// } else {
    // expiry = expiry.Add(30 * 24 * time.Hour)
// }
// 
// Inside utils.SendSuccess()
// utils.SendSuccess(w, "link created", map[string]any{
    // "id":        out.ID,
    // "short_url": out.ShortURL,
    // "status":    out.Status,
    // "plan":      plan,
    // "amount":    rupees,
    // "currency":  "INR",
    // "expiry":    expiry.Format(time.RFC3339),
// })
	// 
	// 
	// 
	// 
	// 
// }

func CreatePaymentLink(w http.ResponseWriter, r *http.Request) {
    var in struct {
        Plan     string                 `json:"plan"`
        Amount   int                    `json:"amount"`
        Customer map[string]interface{} `json:"customer"`
    }

    if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
        utils.SendErr(w, http.StatusBadRequest, "invalid payload")
        return
    }

    plan := strings.ToLower(strings.TrimSpace(in.Plan))
    if plan != "yearly" && plan != "monthly" {
        plan = "monthly"
    }

    rupees := 199
    if plan == "yearly" {
        rupees = 1499
    }
    amountPaise := rupees * 100

    expiry := time.Now().AddDate(0, 1, 0)
    if plan == "yearly" {
        expiry = time.Now().AddDate(1, 0, 0)
    }

    key := os.Getenv("RAZORPAY_KEY_ID")
    secret := os.Getenv("RAZORPAY_KEY_SECRET")
    if key == "" || secret == "" {
        utils.SendErr(w, http.StatusInternalServerError, "razorpay keys missing")
        return
    }

    payload := map[string]any{
        "amount":      amountPaise,
        "currency":    "INR",
        "description": fmt.Sprintf("Animeverse %s subscription", strings.Title(plan)),
        "reference_id": fmt.Sprintf("animeverse-%s-%d",
            plan, time.Now().Unix()),
    }

    if len(in.Customer) > 0 {
        payload["customer"] = in.Customer
    }

    body, _ := json.Marshal(payload)

    reqHTTP, _ := http.NewRequest("POST",
        "https://api.razorpay.com/v1/payment_links",
        bytes.NewReader(body),
    )
    reqHTTP.Header.Set("Content-Type", "application/json")
    reqHTTP.SetBasicAuth(key, secret)

    client := &http.Client{Timeout: 15 * time.Second}
    res, err := client.Do(reqHTTP)
    if err != nil {
        utils.SendErr(w, http.StatusBadGateway, "razorpay unreachable")
        return
    }
    defer res.Body.Close()

    resBody, _ := io.ReadAll(res.Body)
    if res.StatusCode >= 400 {
        utils.SendErr(w, http.StatusBadGateway, string(resBody))
        return
    }

    var out struct {
        ID       string `json:"id"`
        ShortURL string `json:"short_url"`
        Status   string `json:"status"`
    }
    _ = json.Unmarshal(resBody, &out)

    utils.SendSuccess(w, "link created", map[string]any{
        "id":        out.ID,
        "short_url": out.ShortURL,
        "status":    out.Status,
        "plan":      plan,
        "amount":    rupees,
        "expiry":    expiry.Format(time.RFC3339),
    })
}

// 
// ServePaymentQR returns a PNG QR for the provided short_url.
// GET /api/payments/qr?url=<short_url>
func ServePaymentQR(w http.ResponseWriter, r *http.Request) {
    url := r.URL.Query().Get("url")
    if url == "" {
        vars := mux.Vars(r)
        url = vars["id"]
    }
    if url == "" {
        utils.SendErr(w, http.StatusBadRequest, "url required")
        return
    }

    size := 256
    if s := r.URL.Query().Get("size"); s != "" {
        if n, err := strconv.Atoi(s); err == nil {
            size = n
        }
    }

    png, err := qrcode.Encode(url, qrcode.Medium, size)
    if err != nil {
        utils.SendErr(w, http.StatusInternalServerError, "failed to generate QR")
        return
    }

    w.Header().Set("Content-Type", "image/png")
    w.WriteHeader(http.StatusOK)
    _, _ = w.Write(png)
}

// func ServePaymentQR(w http.ResponseWriter, r *http.Request) {
    // url := r.URL.Query().Get("url")
    // if url == "" {
        // vars := mux.Vars(r)
        // url = vars["id"]
    // }
    // if url == "" {
        // utils.SendErr(w, http.StatusBadRequest, "url required")
        // return
    // }
// 
    // png, err := qrcode.Encode(url, qrcode.Medium, 256)
    // if err != nil {
        // utils.SendErr(w, http.StatusInternalServerError, "failed to generate QR")
        // return
    // }
// 
    // w.Header().Set("Content-Type", "image/png")
    // w.WriteHeader(http.StatusOK)
    // _, _ = w.Write(png)
// }

// 
// PollLinkPayments checks Razorpay for payments created for a given link id,
// updates DB entries, and returns found payments.
// GET /api/payments/razorpay/link/{link_id}/poll
// routes: /api/payments/razorpay/link/{link_id}/poll  -> controllers.PollLinkPayments

// PollLinkPayments checks payment status for a Razorpay payment link

func PollLinkPayments(w http.ResponseWriter, r *http.Request) {
    linkID := mux.Vars(r)["link_id"]
    log.Printf("PollLinkPayments linkID = %q", linkID)

    if linkID == "" || !strings.HasPrefix(linkID, "plink_") {
        utils.SendErr(w, http.StatusBadRequest, "valid payment link id (plink_*) required")
        return
    }

    client := &http.Client{Timeout: 10 * time.Second}

    // ✅ Correct Razorpay API endpoint
    req, err := http.NewRequest("GET",
        "https://api.razorpay.com/v1/payment_links/"+linkID,
        nil,
    )
    if err != nil {
        utils.SendErr(w, http.StatusInternalServerError, "failed building razorpay request")
        return
    }

    // ✅ Auth headers
    key := os.Getenv("RAZORPAY_KEY_ID")
    secret := os.Getenv("RAZORPAY_KEY_SECRET")
    req.SetBasicAuth(key, secret)

    resp, err := client.Do(req)
    if err != nil {
        utils.SendErr(w, http.StatusInternalServerError, "razorpay request failed")
        return
    }
    defer resp.Body.Close()

    body, _ := io.ReadAll(resp.Body)

    if resp.StatusCode >= 400 {
        log.Println("❌ Razorpay Error:", string(body))
        utils.SendErr(w, http.StatusBadGateway, "razorpay error: "+string(body))
        return
    }

    // ✅ Parse full Razorpay response
    var link map[string]interface{}
    if err := json.Unmarshal(body, &link); err != nil {
        utils.SendErr(w, http.StatusInternalServerError, "failed to parse razorpay response")
        return
    }

    // ✅ Extract payments from Razorpay response
    var payments []interface{}
    if p, ok := link["payments"].([]interface{}); ok {
        payments = p
    } else {
        payments = []interface{}{}
    }

    utils.SendSuccess(w, "payments fetched", map[string]interface{}{
        "link_id":  linkID,
        "status":   link["status"],
        "amount":   link["amount"],
        "paid":     link["amount_paid"],
        "payments": payments,
    })
}





























































































































































































