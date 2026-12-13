package prom

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestQuery(t *testing.T) {
	var gotQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			t.Errorf("path = %s", r.URL.Path)
		}
		gotQuery = r.FormValue("query")
		w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[
			{"metric":{"pod_namespace":"default"},"value":[1700000000,"7200000"]},
			{"metric":{"pod_namespace":"kube-system"},"value":[1700000000,"3.5"]}]}}`))
	}))
	defer srv.Close()

	got, err := New(srv.URL+"/").Query(context.Background(), "up")
	if err != nil {
		t.Fatal(err)
	}
	if gotQuery != "up" {
		t.Errorf("query = %q, want up", gotQuery)
	}
	if len(got) != 2 || got[0].Labels["pod_namespace"] != "default" || got[0].Value != 7_200_000 || got[1].Value != 3.5 {
		t.Fatalf("unexpected samples: %+v", got)
	}
}

func TestQueryError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"status":"error","errorType":"bad_data","error":"parse error"}`))
	}))
	defer srv.Close()

	if _, err := New(srv.URL).Query(context.Background(), "("); err == nil {
		t.Fatal("expected error")
	}
}
