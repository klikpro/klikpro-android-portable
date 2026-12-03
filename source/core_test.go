package main

import (
	"reflect"
	"testing"
)

func TestList2(t *testing.T){
	x:=parseList("0,LDPlayer,203,170,1,7456,3500,1280,720,160\r\n1,other,0,0,0,-1,-1\n99999,desktop,1,1,1,1,1\nbad\n")
	if len(x)!=2||!active(x[0])||active(x[1])||x[0].pid!=7456{t.Fatal(x)}
}
func TestOneClickPlan(t *testing.T){
	cases:=[]struct{name string; xs []instance;configured bool;want startupPlan;fail bool}{
		{"new cold",[]instance{{index:0}},false,startupPlan{true,true},false},
		{"configured cold",[]instance{{index:0}},true,startupPlan{false,true},false},
		{"already running",[]instance{{index:0,running:true}},false,startupPlan{},false},
		{"starting",[]instance{{index:0,pid:42}},false,startupPlan{},false},
		{"other running",[]instance{{index:0},{index:1,vmPID:42}},false,startupPlan{},true},
		{"missing default",[]instance{{index:1}},false,startupPlan{},true},
	}
	for _,c:=range cases{t.Run(c.name,func(t *testing.T){p,e:=plan(c.xs,c.configured);if p!=c.want||(e!=nil)!=c.fail{t.Fatal(p,e)}})}
}
func TestEcoUsesDocumentedCLI(t *testing.T){
	want:=[]string{"modify","--index","0","--cpu","2","--memory","2048","--resolution","1280,720,160","--autorotate","1"}
	if !reflect.DeepEqual(ecoArgs(),want){t.Fatal(ecoArgs())}
	if !cliError("Error: invalid parameter")||cliError("OK"){t.Fatal("CLI error detection")}
}
