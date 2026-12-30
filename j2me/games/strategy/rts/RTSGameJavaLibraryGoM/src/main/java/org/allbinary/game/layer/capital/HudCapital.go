/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2002 AllBinary 
 *  
 * By agreeing to this license you and any business entity you represent are 
 * legally bound to the AllBinary Open License Version 1 legal agreement. 
 *  
 * You may obtain the AllBinary Open License Version 1 legal agreement from 
 * AllBinary or the root directory of AllBinary's AllBinary Platform repository. 
 *  
 * Created By: Travis Berthelot 
 *   
 */
// Generated Code Do Not Modify

package ag
// GoLazyPackageConverter: moved to the ag Go package (uses ag classes)

import (
    "errors"
    "fmt"
    "math"
    "math/rand"
    "os"
    "reflect"
    "runtime"
    "strconv"
    "strings"
    "time"
    "unicode"
    . "org/allbinary"
)

var _ = errors.New
var _ = fmt.Sprint
var _ = math.Abs
var _ = rand.Float64
var _ = os.Exit
var _ = reflect.TypeOf
var _ = runtime.GC
var _ = strconv.Itoa
var _ = strings.Contains
var _ = time.Now
var _ = unicode.IsDigit
var _ = Java_Equals

type HudCapital struct {
    Capital
    CapitalGraphic INumberStringHud
}


func (this *HudCapital) initFields() {
    
}


func NewHudCapital(moneyGraphic INumberStringHud) *HudCapital {
moneyGraphic = JavaDesktopDynamic(moneyGraphic)

javaObject := new(HudCapital)
 return JavaInit_NewHudCapital(javaObject, javaObject, moneyGraphic) }
func JavaInit_NewHudCapital(this *HudCapital, javaSelf any, moneyGraphic INumberStringHud) *HudCapital {
moneyGraphic = JavaDesktopDynamic(moneyGraphic)

    
    JavaInit_NewCapital(&this.Capital, javaSelf)
    this.initFields()
        this.CapitalGraphic = moneyGraphic
    return this
}


func (this *HudCapital) RemoveMoney(points int) {
        this.Capital.RemoveMoney(points)
        this.CapitalGraphic.Reduce(points)
}


func (this *HudCapital) GetTotalMoney() int {
        return this.CapitalGraphic.Get()
}


func (this *HudCapital) AddMoney(points int) {
        this.Capital.AddMoney(points)
        this.CapitalGraphic.Add(points)
}
