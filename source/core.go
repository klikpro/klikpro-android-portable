package main

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const version = "0.3.0"
const installerURL = "https://res.ldrescdn.com/download/package/LDPlayer9.0.exe?n=LDPlayer9.0_ens_1001_ld.exe"

type instance struct {
	index int
	title string
	hwnd, bind uint64
	running bool
	pid, vmPID uint32
}

func parseList(s string) []instance {
	var out []instance
	for _, l := range strings.Split(strings.ReplaceAll(s,"\r",""),"\n") {
		p:=strings.Split(strings.TrimSpace(l),",")
		if len(p)<7 {continue}
		n,e:=strconv.Atoi(strings.TrimSpace(p[0]))
		if e!=nil||n<0||n==99999{continue}
		a:=strings.TrimSpace(p[4]);if a!="0"&&a!="1"{continue}
		num:=func(t string,bits int)uint64{v,_:=strconv.ParseUint(strings.TrimSpace(t),10,bits);return v}
		out=append(out,instance{n,p[1],num(p[2],64),num(p[3],64),a=="1",uint32(num(p[5],32)),uint32(num(p[6],32))})
	}
	return out
}
func active(x instance)bool{return x.running||x.pid>0||x.vmPID>0||x.hwnd>0}
func target(xs []instance)(instance,error){
	for _,x:=range xs{if x.index==0{return x,nil}}
	return instance{},errors.New("Instance default 0 tidak ditemukan. Selesaikan instalasi resmi LDPlayer 9 dan buat instance default melalui pengelola resminya.")
}
func ecoArgs()[]string{return []string{"modify","--index","0","--cpu","2","--memory","2048","--resolution","1280,720,160","--autorotate","1"}}
type startupPlan struct{apply, launch bool}
func plan(xs []instance,configured bool)(startupPlan,error){
	x,e:=target(xs);if e!=nil{return startupPlan{},e}
	if active(x){return startupPlan{},nil}
	for _,i:=range xs{if i.index!=0&&active(i){return startupPlan{},errors.New("Instance LDPlayer lain sedang aktif. Tutup sendiri dahulu agar mode satu Android tetap ringan.")}}
	return startupPlan{apply:!configured,launch:true},nil
}
func cliError(out string)bool{
	for _,line:=range strings.Split(strings.ToLower(out),"\n"){
		s:=strings.TrimSpace(line)
		if strings.HasPrefix(s,"error")||strings.HasPrefix(s,"failed")||strings.HasPrefix(s,"failure")||strings.Contains(s,"unknown command")||strings.Contains(s,"invalid parameter"){return true}
	}
	return false
}
func formatResult(out string,e error)error{
	if e!=nil{return fmt.Errorf("%w (%s)",e,strings.TrimSpace(out))}
	if cliError(out){return fmt.Errorf("LDPlayer: %s",strings.TrimSpace(out))}
	return nil
}
