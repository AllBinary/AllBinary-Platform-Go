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

type PaintableLayerComposite struct {
    Paintable
    PaintableArray []ILayer
}


func (this *PaintableLayerComposite) initFields() {
    
}


func NewPaintableLayerComposite(paintableArray []ILayer) *PaintableLayerComposite {
javaObject := new(PaintableLayerComposite)
 return JavaInit_NewPaintableLayerComposite(javaObject, javaObject, paintableArray) }
func JavaInit_NewPaintableLayerComposite(this *PaintableLayerComposite, javaSelf any, paintableArray []ILayer) *PaintableLayerComposite {
    
    JavaInit_NewPaintable(&this.Paintable, javaSelf)
    this.initFields()
        this.PaintableArray = paintableArray
    return this
}


func (this *PaintableLayerComposite) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        for index := int(len(this.PaintableArray)); Java_PreDecrement(&index) >= 0;  {
            this.PaintableArray[index].Paint(graphics)
        }
}


func (this *PaintableLayerComposite) PaintThreed(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        var paintableInterface PaintableInterface; _ = paintableInterface
        for index := int(len(this.PaintableArray)); Java_PreDecrement(&index) >= 0;  {
            paintableInterface = func() PaintableInterface { value := any(this.PaintableArray[index]); if value == nil { var zero PaintableInterface; return zero }; return value.(PaintableInterface) }()
            paintableInterface.PaintThreed(graphics)
        }
}
