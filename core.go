package main

import ("encoding/json";"fmt";"math";"sort")
type Obs struct{ID string `json:"id"`;Project string `json:"project"`;Species string `json:"species"`;Verified bool `json:"verified"`;HasPhoto bool `json:"has_photo"`;HasLocation bool `json:"has_location"`}
type Input struct{Observations []Obs `json:"observations"`}
var DEMO = Input{Observations: []Obs{{"obs-1","River birds","heron",true,true,true},{"obs-2","River birds","egret",true,true,false},{"obs-3","River birds","heron",false,false,true},{"obs-4","Night sky","meteor",true,true,true},{"obs-5","Night sky","meteor",true,true,true}}}
func r2(x float64) float64 { return math.Round(x*100)/100 }
func analyze(in Input) (map[string]any,error) {
 if len(in.Observations)==0 { return nil,fmt.Errorf("observations[] required") }
 seen:=map[string]int{}; dups:=0; verified:=0; complete:=0
 type proj struct{Total,Verified,Complete int}
 projects:=map[string]*proj{}
 for _,o:=range in.Observations {
  key:=o.Project+"|"+o.Species; seen[key]++; if seen[key]>1 {dups++}
  if o.Verified {verified++}
  if o.HasPhoto && o.HasLocation && o.Species!="" {complete++}
  p:=projects[o.Project]; if p==nil {p=&proj{};projects[o.Project]=p}
  p.Total++; if o.Verified {p.Verified++}; if o.HasPhoto && o.HasLocation {p.Complete++}
 }
 total:=float64(len(in.Observations))
 vPct:=r2(float64(verified)/total*100); cPct:=r2(float64(complete)/total*100)
 score:=r2(0.5*vPct+0.4*cPct-5*float64(dups)); if score<0 {score=0}
 names:=make([]string,0); for k:=range projects {names=append(names,k)}; sort.Strings(names)
 plist:=[]any{}; for _,name:=range names {p:=projects[name]; plist=append(plist,map[string]any{"project":name,"total":p.Total,"verified":p.Verified,"complete":p.Complete})}
 metrics:=[]any{map[string]any{"label":"observations","value":len(in.Observations)},map[string]any{"label":"verified %","value":vPct},map[string]any{"label":"complete %","value":cPct},map[string]any{"label":"duplicates","value":dups},map[string]any{"label":"score","value":score}}
 return map[string]any{"agent":"ara1692","count":len(in.Observations),"score":score,"verified_percent":vPct,"complete_percent":cPct,"duplicates":dups,"projects":plist,"metrics":metrics,"notes":[]string{"duplicate = same project+species seen again; score = 0.5*verified% + 0.4*complete% - 5*duplicates"}},nil
}
func analyzeJSON(b []byte) ([]byte,error) { var in Input; if err:=json.Unmarshal(b,&in);err!=nil{return nil,err}; r,err:=analyze(in); if err!=nil{return nil,err}; return json.MarshalIndent(r,"","  ") }
func graficoSVG() string {
 r,_:=analyze(DEMO); metrics:=r["metrics"].([]any); mx:=1.0
 vals:=[]float64{}; labels:=[]string{}
 for _,m:=range metrics {mm:=m.(map[string]any); labels=append(labels,mm["label"].(string)); var v float64; switch x:=mm["value"].(type){case int: v=float64(x); case float64: v=x}; vals=append(vals,v); if math.Abs(v)>mx{mx=math.Abs(v)}}
 bars:=""; for i,v:=range vals {w:=math.Max(4,math.Abs(v)/mx*420); y:=70+i*52
  bars+=fmt.Sprintf(`<text x="30" y="%d" fill="#dbeafe" font-size="15">%s</text><rect x="230" y="%d" width="%.1f" height="26" rx="8" fill="#e879f9"/><text x="%.1f" y="%d" fill="#fff" font-size="15">%v</text>`,y+18,labels[i],y,w,240+w,y+18,metrics[i].(map[string]any)["value"])}
 h:=90+len(vals)*52
 return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="760" height="%d" viewBox="0 0 760 %d"><rect width="760" height="%d" rx="24" fill="#0b1220"/><text x="30" y="42" fill="#fff" font-size="24" font-family="sans-serif">Citizen Science Lab — demo</text>%s</svg>`+"\n",h,h,h,bars)
}
