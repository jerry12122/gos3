package internal

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
)

// newFakeS3 建立只支援列表的假 S3，共有 total 個物件；第一個物件沒有 LastModified
func newFakeS3(t *testing.T, total int) S3ClientInterface {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		start, _ := strconv.Atoi(q.Get("continuation-token"))
		limit, _ := strconv.Atoi(q.Get("max-keys"))
		if limit > maxKeysPerPage {
			t.Errorf("max-keys = %d，超過 S3 上限", limit)
		}
		end := min(start+limit, total)

		w.Header().Set("Content-Type", "application/xml")
		fmt.Fprintf(w, `<ListBucketResult><IsTruncated>%t</IsTruncated>`, end < total)
		if end < total {
			fmt.Fprintf(w, `<NextContinuationToken>%d</NextContinuationToken>`, end)
		}
		for i := start; i < end; i++ {
			fmt.Fprintf(w, `<Contents><Key>k%d</Key><Size>1</Size>`, i)
			if i > 0 {
				fmt.Fprint(w, `<LastModified>2026-01-02T03:04:05Z</LastModified>`)
			}
			fmt.Fprint(w, `</Contents>`)
		}
		fmt.Fprint(w, `</ListBucketResult>`)
	}))
	t.Cleanup(srv.Close)

	// Region 留空，確認會使用預設值
	c, err := NewS3Client(&Config{Endpoint: strings.TrimPrefix(srv.URL, "http://"), Bucket: "bucket", AccessKey: "a", Secret: "s"})
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestListObjects_分頁(t *testing.T) {
	for _, tt := range []struct {
		total   int
		maxKeys int32
		want    int
	}{
		{0, 1000, 0},
		{5, 1000, 5},
		{1000, 1000, 1000},
		{2500, 7, 7},
		{2500, 1000, 1000},
		{2500, 1100, 1100},
		{2500, 9999, 2500},
	} {
		t.Run(fmt.Sprintf("%d取%d", tt.total, tt.maxKeys), func(t *testing.T) {
			objs, err := newFakeS3(t, tt.total).ListObjects(context.Background(), "bucket", "", tt.maxKeys)
			if err != nil {
				t.Fatal(err)
			}
			if len(objs) != tt.want {
				t.Fatalf("取得 %d 個物件, want %d", len(objs), tt.want)
			}
			for i, o := range objs {
				if o.Key != fmt.Sprintf("k%d", i) {
					t.Fatalf("第 %d 個物件為 %s，有遺漏或重複", i, o.Key)
				}
			}
			if len(objs) > 1 && (objs[0].LastModified != "" || objs[1].LastModified != "2026-01-02 03:04:05") {
				t.Errorf("LastModified = %q, %q", objs[0].LastModified, objs[1].LastModified)
			}
		})
	}
}
