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

package allbinary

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

type RTSLayerInfoPaintable struct {
    InitUpdatePaintable
    InitUpdatePaintableField IInitUpdatePaintable
}


func (this *RTSLayerInfoPaintable) initFields() {
    this.InitUpdatePaintableField = NullInitUpdatePaintable_GetInstance()
}


func NewRTSLayerInfoPaintable() *RTSLayerInfoPaintable {
javaObject := new(RTSLayerInfoPaintable)
 return JavaInit_NewRTSLayerInfoPaintable(javaObject, javaObject) }
func JavaInit_NewRTSLayerInfoPaintable(this *RTSLayerInfoPaintable, javaSelf any) *RTSLayerInfoPaintable {
    
    JavaInit_NewInitUpdatePaintable(&this.InitUpdatePaintable, javaSelf)
    this.initFields()
    return this
}


func (this *RTSLayerInfoPaintable) Update() {
        this.InitUpdatePaintableField.Update()
}


func (this *RTSLayerInfoPaintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.InitUpdatePaintableField.Paint(graphics)
}


func (this *RTSLayerInfoPaintable) UpdateRTSLayerInfoInit(hudPaintable IInitUpdatePaintable) {
hudPaintable = JavaDesktopDynamic(hudPaintable)

        this.InitUpdatePaintableField = hudPaintable
}


func (this *RTSLayerInfoPaintable) UpdateRTSLayerInfoSelection(hudPaintable ISelectionHudPaintable) {
hudPaintable = JavaDesktopDynamic(hudPaintable)

        hudPaintable.UpdateSelectionInfo()
        this.InitUpdatePaintableField = hudPaintable
}
