package main

import ("encoding/json";"fmt";"io";"net/http";"os")
func main(){
 if len(os.Args)<2 {fmt.Println("usage: ara1692 demo|analyze <file.json>|grafico [path]|serve|--version");return}
 switch os.Args[1] {
 case "--version","version": fmt.Println("ara1692 1.0.0")
 case "demo": r,_:=analyze(DEMO); b,_:=json.MarshalIndent(r,"","  "); fmt.Println(string(b))
 case "analyze": b,err:=os.ReadFile(os.Args[2]); if err!=nil{panic(err)}; out,err:=analyzeJSON(b); if err!=nil{fmt.Fprintln(os.Stderr,err);os.Exit(1)}; fmt.Println(string(out))
 case "grafico": if len(os.Args)>2 {os.WriteFile(os.Args[2],[]byte(graficoSVG()),0644)} else {fmt.Print(graficoSVG())}
 case "serve":
  http.HandleFunc("/",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","text/html; charset=utf-8");io.WriteString(w,PAGE)})
  http.HandleFunc("/api/health",func(w http.ResponseWriter,r *http.Request){w.Header().Set("Content-Type","application/json");io.WriteString(w,`{"ok":true,"agente":"ara1692","porta":16920}`)})
  http.HandleFunc("/api/demo",func(w http.ResponseWriter,r *http.Request){res,_:=analyze(DEMO);json.NewEncoder(w).Encode(map[string]any{"input":DEMO,"result":res})})
  http.HandleFunc("/api/analyze",func(w http.ResponseWriter,r *http.Request){b,_:=io.ReadAll(r.Body);out,err:=analyzeJSON(b);if err!=nil{w.WriteHeader(400);fmt.Fprintf(w,`{"error":%q}`,err.Error());return};w.Header().Set("Content-Type","application/json");w.Write(out)})
  fmt.Println("ara1692 http://127.0.0.1:16920"); http.ListenAndServe("127.0.0.1:16920",nil)
 default: fmt.Fprintln(os.Stderr,"unknown command"); os.Exit(2)
 }
}
