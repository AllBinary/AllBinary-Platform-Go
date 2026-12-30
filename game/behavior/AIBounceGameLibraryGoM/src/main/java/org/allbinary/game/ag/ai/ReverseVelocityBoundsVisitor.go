/*
 *
 * AllBinary Open License Version 1
 * Copyright (c) 2011 AllBinary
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

type ReverseVelocityBoundsVisitor struct {
javaDesktopSelf any

    LogUtil *LogUtil
    VelocityInterface VelocityInterface
    LayerInterface LayerInterface
}

// Implements BoundsVisitorInterface

// The Java class ReverseVelocityBoundsVisitor has subclasses so its variables are this interface
type IReverseVelocityBoundsVisitor interface {
    ReverseVelocityBoundsVisitor_() *ReverseVelocityBoundsVisitor
    GetX() int
    GetY() int
    MinX()
    MaxX()
    MinY()
    MaxY()
}

func (this *ReverseVelocityBoundsVisitor) ReverseVelocityBoundsVisitor_() *ReverseVelocityBoundsVisitor {
    return this
}


func (this *ReverseVelocityBoundsVisitor) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
    
}


func NewReverseVelocityBoundsVisitor(layerInterface LayerInterface) *ReverseVelocityBoundsVisitor {
layerInterface = JavaDesktopDynamic(layerInterface)

javaObject := new(ReverseVelocityBoundsVisitor)
 return JavaInit_NewReverseVelocityBoundsVisitor(javaObject, javaObject, layerInterface) }
func JavaInit_NewReverseVelocityBoundsVisitor(this *ReverseVelocityBoundsVisitor, javaSelf any, layerInterface LayerInterface) *ReverseVelocityBoundsVisitor {
layerInterface = JavaDesktopDynamic(layerInterface)

this.javaDesktopSelf = javaSelf

    
    this.initFields()
        this.LayerInterface = layerInterface
        var velocityInterfaceCompositeInterface VelocityInterfaceCompositeInterface = func() VelocityInterfaceCompositeInterface { value := any(layerInterface); if value == nil { var zero VelocityInterfaceCompositeInterface; return zero }; return value.(VelocityInterfaceCompositeInterface) }(); _ = velocityInterfaceCompositeInterface
        this.VelocityInterface = func() VelocityInterface { value := any(velocityInterfaceCompositeInterface.GetVelocityProperties()); if value == nil { var zero VelocityInterface; return zero }; return value.(VelocityInterface) }()
    return this
}


func (this *ReverseVelocityBoundsVisitor) GetX() int {
        return this.LayerInterface.GetXP()
}


func (this *ReverseVelocityBoundsVisitor) GetY() int {
        return this.LayerInterface.GetYP()
}


func (this *ReverseVelocityBoundsVisitor) MinX() {
        if this.VelocityInterface.GetVelocityXBasicDecimalP().GetUnscaled() < 0 {
            this.VelocityInterface.GetVelocityXBasicDecimalP().Multiplyint(-1)
        }
}


func (this *ReverseVelocityBoundsVisitor) MaxX() {
        if this.VelocityInterface.GetVelocityXBasicDecimalP().GetUnscaled() > 0 {
            this.VelocityInterface.GetVelocityXBasicDecimalP().Multiplyint(-1)
        }
}


func (this *ReverseVelocityBoundsVisitor) MinY() {
        if this.VelocityInterface.GetVelocityYBasicDecimalP().GetUnscaled() < 0 {
            this.VelocityInterface.GetVelocityYBasicDecimalP().Multiplyint(-1)
        }
}


func (this *ReverseVelocityBoundsVisitor) MaxY() {
        if this.VelocityInterface.GetVelocityYBasicDecimalP().GetUnscaled() > 0 {
            this.VelocityInterface.GetVelocityYBasicDecimalP().Multiplyint(-1)
        }
}

func (this *ReverseVelocityBoundsVisitor) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ReverseVelocityBoundsVisitor) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
