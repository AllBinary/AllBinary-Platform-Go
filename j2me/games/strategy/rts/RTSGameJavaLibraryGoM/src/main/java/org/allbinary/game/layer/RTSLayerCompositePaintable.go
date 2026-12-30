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

type RTSLayerCompositePaintable struct {
javaDesktopSelf any

    Paintable
    UpgradeCost string
    DownGradeCost string
    UPGRADE string
    DOWNGRADE string
    UpgradableRTSLayerHudPaintable *UpgradableRTSLayerHudPaintable
}

// The Java class RTSLayerCompositePaintable has subclasses so its variables are this interface
type IRTSLayerCompositePaintable interface {
    IPaintable
    RTSLayerCompositePaintable_() *RTSLayerCompositePaintable
    Update(rtsLayer IRTSLayer)
    Paint(graphics IGraphics)
    SetUpgradeCost(upgradeCost string)
    GetUpgradeCost() string
    SetDownGradeCost(downGradeCost string)
    GetDownGradeCost() string
}

func (this *RTSLayerCompositePaintable) RTSLayerCompositePaintable_() *RTSLayerCompositePaintable {
    return this
}


func (this *RTSLayerCompositePaintable) initFields() {
    this.UpgradeCost = StringUtil_GetInstance().EMPTY_STRING
    this.DownGradeCost = StringUtil_GetInstance().EMPTY_STRING
    this.UPGRADE = "Up: $"
    this.DOWNGRADE = "Down: $-"
    
}


func NewRTSLayerCompositePaintable(upgradableRTSLayerHudPaintable *UpgradableRTSLayerHudPaintable) *RTSLayerCompositePaintable {
javaObject := new(RTSLayerCompositePaintable)
 return JavaInit_NewRTSLayerCompositePaintable(javaObject, javaObject, upgradableRTSLayerHudPaintable) }
func JavaInit_NewRTSLayerCompositePaintable(this *RTSLayerCompositePaintable, javaSelf any, upgradableRTSLayerHudPaintable *UpgradableRTSLayerHudPaintable) *RTSLayerCompositePaintable {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewPaintable(&this.Paintable, javaSelf)
    this.initFields()
        this.UpgradableRTSLayerHudPaintable = upgradableRTSLayerHudPaintable
    return this
}


func (this *RTSLayerCompositePaintable) Update(rtsLayer IRTSLayer) {
rtsLayer = JavaDesktopDynamic(rtsLayer)

        if rtsLayer.IsUpgradeable() {
            this.SetUpgradeCost(JavaDesktopString(NewStringMaker().Append(this.UPGRADE).Appendint(rtsLayer.GetUpgradeCost())))
        } else {
            this.SetUpgradeCost(StringUtil_GetInstance().EMPTY_STRING)
        }
        if rtsLayer.IsDowngradeable() {
            this.SetDownGradeCost(JavaDesktopString(NewStringMaker().Append(this.DOWNGRADE).Appendint(rtsLayer.GetDowngradeCost())))
        } else {
            this.SetDownGradeCost(StringUtil_GetInstance().EMPTY_STRING)
        }
}


func (this *RTSLayerCompositePaintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        graphics.DrawString(this.GetDownGradeCost(), this.UpgradableRTSLayerHudPaintable.TextX, this.UpgradableRTSLayerHudPaintable.CostY1, 0)
        graphics.DrawString(this.GetUpgradeCost(), this.UpgradableRTSLayerHudPaintable.TextX, this.UpgradableRTSLayerHudPaintable.CostY, 0)
}


func (this *RTSLayerCompositePaintable) SetUpgradeCost(upgradeCost string) {
        this.UpgradeCost = upgradeCost
}


func (this *RTSLayerCompositePaintable) GetUpgradeCost() string {
        return this.UpgradeCost
}


func (this *RTSLayerCompositePaintable) SetDownGradeCost(downGradeCost string) {
        this.DownGradeCost = downGradeCost
}


func (this *RTSLayerCompositePaintable) GetDownGradeCost() string {
        return this.DownGradeCost
}

func (this *RTSLayerCompositePaintable) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *RTSLayerCompositePaintable) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
