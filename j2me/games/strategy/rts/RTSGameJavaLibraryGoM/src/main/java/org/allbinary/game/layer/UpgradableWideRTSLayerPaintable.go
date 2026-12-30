/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2003 AllBinary 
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

type UpgradableWideRTSLayerPaintable struct {
    RTSLayerCompositePaintable
    Cost string
}


func (this *UpgradableWideRTSLayerPaintable) initFields() {
    this.Cost = StringUtil_GetInstance().EMPTY_STRING
}


func NewUpgradableWideRTSLayerPaintable(upgradableRTSLayerHudPaintable *UpgradableRTSLayerHudPaintable) *UpgradableWideRTSLayerPaintable {
javaObject := new(UpgradableWideRTSLayerPaintable)
 return JavaInit_NewUpgradableWideRTSLayerPaintable(javaObject, javaObject, upgradableRTSLayerHudPaintable) }
func JavaInit_NewUpgradableWideRTSLayerPaintable(this *UpgradableWideRTSLayerPaintable, javaSelf any, upgradableRTSLayerHudPaintable *UpgradableRTSLayerHudPaintable) *UpgradableWideRTSLayerPaintable {
    
        JavaInit_NewRTSLayerCompositePaintable(&this.RTSLayerCompositePaintable, javaSelf, upgradableRTSLayerHudPaintable)
        this.initFields()
    return this
}


func (this *UpgradableWideRTSLayerPaintable) Update(rtsLayer IRTSLayer) {
rtsLayer = JavaDesktopDynamic(rtsLayer)

        this.RTSLayerCompositePaintable.Update(rtsLayer)
        this.SetCost(JavaDesktopString(NewStringMaker().Append(this.GetUpgradeCost()).Append(CommonSeps_GetInstance().SPACE).Append(this.GetDownGradeCost())))
}


func (this *UpgradableWideRTSLayerPaintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        graphics.DrawString(this.GetCost(), this.UpgradableRTSLayerHudPaintable.TextX, this.UpgradableRTSLayerHudPaintable.CostY, 0)
}


func (this *UpgradableWideRTSLayerPaintable) SetCost(cost string) {
        this.Cost = cost
}


func (this *UpgradableWideRTSLayerPaintable) GetCost() string {
        return this.Cost
}
