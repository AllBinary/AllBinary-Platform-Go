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

//Was a nested class of ProgressCanvas. It paints the gauge of its ProgressCanvas.
type ProgressPaintable struct {
    Paintable
    ProgressCanvas IProgressCanvas
}


func (this *ProgressPaintable) initFields() {
    
}


func NewProgressPaintable(progressCanvas IProgressCanvas) *ProgressPaintable {
    this := &ProgressPaintable{}
    this.Paintable = *NewPaintable()
    this.initFields()
        this.ProgressCanvas = progressCanvas
    return this
}


func (this *ProgressPaintable) Paint(graphics IGraphics) {
        this.ProgressCanvas.Paint2(graphics)
}

