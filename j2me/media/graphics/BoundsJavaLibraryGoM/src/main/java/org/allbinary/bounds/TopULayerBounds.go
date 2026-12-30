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

type TopULayerBounds struct {
javaDesktopSelf any

    LayerBounds
}

// The Java class TopULayerBounds has subclasses so its variables are this interface
type ITopULayerBounds interface {
    ILayerBounds
    TopULayerBounds_() *TopULayerBounds
    Visit(boundsVisitorInterface BoundsVisitorInterface)
}

func (this *TopULayerBounds) TopULayerBounds_() *TopULayerBounds {
    return this
}



func NewTopULayerBounds(rectangle *Rectangle) *TopULayerBounds {
javaObject := new(TopULayerBounds)
 return JavaInit_NewTopULayerBounds(javaObject, javaObject, rectangle) }
func JavaInit_NewTopULayerBounds(this *TopULayerBounds, javaSelf any, rectangle *Rectangle) *TopULayerBounds {
this.javaDesktopSelf = javaSelf

    
        JavaInit_NewLayerBounds(&this.LayerBounds, javaSelf, rectangle)
    return this
}


func (this *TopULayerBounds) Visit(boundsVisitorInterface BoundsVisitorInterface) {
boundsVisitorInterface = JavaDesktopDynamic(boundsVisitorInterface)

        if boundsVisitorInterface.GetX() > this.Rectangle.GetMaxX() {
            boundsVisitorInterface.MaxX()
        }
        if boundsVisitorInterface.GetX() < this.Rectangle.GetPoint().GetX() {
            boundsVisitorInterface.MinX()
        }
        if boundsVisitorInterface.GetY() < this.Rectangle.GetPoint().GetY() {
            boundsVisitorInterface.MinY()
        }
}

func (this *TopULayerBounds) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *TopULayerBounds) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
