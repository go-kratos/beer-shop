package apijson_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	v1 "github.com/go-kratos/beer-shop/api/beershop/v1"
	"github.com/go-kratos/beer-shop/internal/biz"
	"github.com/go-kratos/beer-shop/pkg/apijson"
	khttp "github.com/go-kratos/kratos/v3/transport/http"
)

func TestContractJSONUsesCamelCaseNumbersAndEmptyArrays(t *testing.T) {
	data, err := apijson.Marshal(&v1.ListProductsReply{Items: []*v1.Product{{Id: 7, Sku: "IPA", Name: "测试", PriceCents: 1234, GalleryUrls: []string{}, Status: "ACTIVE"}}, Total: 1, Page: 1, PageSize: 12})
	if err != nil {
		t.Fatal(err)
	}
	json := string(data)
	for _, expected := range []string{`"priceCents":1234`, `"galleryUrls":[]`, `"createdAt":""`, `"status":"ACTIVE"`, `"pageSize":12`} {
		if !strings.Contains(json, expected) {
			t.Errorf("response %s does not contain %s", json, expected)
		}
	}
	if strings.Contains(json, `"priceCents":"1234"`) || strings.Contains(json, "price_cents") {
		t.Fatalf("non-contract JSON: %s", json)
	}
	empty, err := apijson.Marshal(&v1.ListProductsReply{Items: []*v1.Product{}})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(empty), `"items":[]`) {
		t.Fatalf("empty list must be []: %s", empty)
	}
}

func TestErrorEncoderIncludesMetadata(t *testing.T) {
	response := httptest.NewRecorder()
	apijson.ErrorEncoder(response, httptest.NewRequest(http.MethodGet, "/", nil), biz.ErrUnauthorized)
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d", response.Code)
	}
	body := response.Body.String()
	for _, expected := range []string{`"code":401`, `"reason":"UNAUTHORIZED"`, `"message":`, `"metadata":{}`} {
		if !strings.Contains(body, expected) {
			t.Errorf("error body %s missing %s", body, expected)
		}
	}
}

func TestRequestDecoderAcceptsLowerCamelInt64Numbers(t *testing.T) {
	request := httptest.NewRequest(http.MethodPost, "/api/v1/cart/items", strings.NewReader(`{"productId":42,"quantity":3}`))
	request.Header.Set("Content-Type", "application/json")
	var input v1.AddCartItemRequest
	if err := apijson.RequestDecoder(request, &input); err != nil {
		t.Fatalf("RequestDecoder() error = %v", err)
	}
	if input.ProductId != 42 || input.Quantity != 3 {
		t.Fatalf("decoded input productId=%d quantity=%d", input.ProductId, input.Quantity)
	}
}

type catalogHTTPStub struct{ lastList *v1.ListProductsRequest }

func (s *catalogHTTPStub) ListProducts(_ context.Context, request *v1.ListProductsRequest) (*v1.ListProductsReply, error) {
	s.lastList = request
	return &v1.ListProductsReply{Items: []*v1.Product{}, Page: request.Page, PageSize: request.PageSize}, nil
}
func (s *catalogHTTPStub) GetProduct(_ context.Context, request *v1.ProductRequest) (*v1.ProductReply, error) {
	return &v1.ProductReply{Product: &v1.Product{Id: request.Id, PriceCents: 3456, GalleryUrls: []string{}, Status: "ACTIVE"}}, nil
}
func (s *catalogHTTPStub) GetStyles(_ context.Context, _ *v1.Empty) (*v1.StylesReply, error) {
	return &v1.StylesReply{Styles: []string{}}, nil
}

func TestGeneratedHTTPRoutesAndQueryBinding(t *testing.T) {
	stub := &catalogHTTPStub{}
	server := khttp.NewServer(khttp.ResponseEncoder(apijson.ResponseEncoder), khttp.RequestDecoder(apijson.RequestDecoder))
	v1.RegisterCatalogServiceHTTPServer(server, stub)
	request := httptest.NewRequest(http.MethodGet, "/api/v1/products?page=2&pageSize=25&featured=false", nil)
	response := httptest.NewRecorder()
	server.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("list status = %d body=%s", response.Code, response.Body.String())
	}
	if stub.lastList == nil || stub.lastList.Page != 2 || stub.lastList.PageSize != 25 || stub.lastList.Featured == nil || *stub.lastList.Featured {
		t.Fatalf("query binding = %+v", stub.lastList)
	}
	if !strings.Contains(response.Body.String(), `"items":[]`) {
		t.Fatalf("list body = %s", response.Body.String())
	}
	response = httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/products/styles", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"styles":[]`) {
		t.Fatalf("styles route = %d %s", response.Code, response.Body.String())
	}
	response = httptest.NewRecorder()
	server.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/api/v1/products/9", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"product"`) || !strings.Contains(response.Body.String(), `"priceCents":3456`) {
		t.Fatalf("detail route = %d %s", response.Code, response.Body.String())
	}
}
