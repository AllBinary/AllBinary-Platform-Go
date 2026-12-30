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

type PaintableComposite struct {
    Paintable
    PaintableArray []PaintableInterface
}


func (this *PaintableComposite) initFields() {
    
}


func NewPaintableComposite(paintableArray []PaintableInterface) *PaintableComposite {
javaObject := new(PaintableComposite)
 return JavaInit_NewPaintableComposite(javaObject, javaObject, paintableArray) }
func JavaInit_NewPaintableComposite(this *PaintableComposite, javaSelf any, paintableArray []PaintableInterface) *PaintableComposite {
    
    JavaInit_NewPaintable(&this.Paintable, javaSelf)
    this.initFields()
        this.PaintableArray = paintableArray
    return this
}


func (this *PaintableComposite) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        for index := int(len(this.PaintableArray) - 1); index >= 0; index-- {
            this.PaintableArray[index].Paint(graphics)
        }
}


func (this *PaintableComposite) PaintThreed(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        for index := int(len(this.PaintableArray) - 1); index >= 0; index-- {
            this.PaintableArray[index].PaintThreed(graphics)
        }
}

