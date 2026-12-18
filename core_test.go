package main

import ("encoding/json";"os";"regexp";"strings";"testing")
func TestDemo(t *testing.T){r,err:=analyze(DEMO);if err!=nil{t.Fatal(err)};if r["count"].(int)!=5{t.Fatal(r)};if r["score"].(float64)!=54{t.Fatal(r["score"])}}
func TestInvalid(t *testing.T){if _,err:=analyze(Input{});err==nil{t.Fatal("expected error")}}
func TestTrilingual(t *testing.T){
 m:=regexp.MustCompile(`(?s)const I18N=(\{.*?\});\n`).FindStringSubmatch(PAGE);if m==nil{t.Fatal("no I18N")}
 var d map[string]map[string]string; if err:=json.Unmarshal([]byte(m[1]),&d);err!=nil{t.Fatal(err)}
 if len(d["en"])!=len(d["pt"])||len(d["en"])!=len(d["es"]){t.Fatal("key parity")}
 for k:=range d["en"]{if _,ok:=d["pt"][k];!ok{t.Fatal(k)};if _,ok:=d["es"][k];!ok{t.Fatal(k)}}
 if !strings.Contains(PAGE,"localStorage"){t.Fatal("localStorage")}
}
func TestReadmes(t *testing.T){for _,f:=range []string{"README.md","README.pt-BR.md","README.es.md"}{b,err:=os.ReadFile(f);if err!=nil{t.Fatal(err)};if !strings.Contains(string(b),"README.es.md"){t.Fatal(f)}}}
func TestGrafico(t *testing.T){if graficoSVG()!=graficoSVG(){t.Fatal("not deterministic")}}
