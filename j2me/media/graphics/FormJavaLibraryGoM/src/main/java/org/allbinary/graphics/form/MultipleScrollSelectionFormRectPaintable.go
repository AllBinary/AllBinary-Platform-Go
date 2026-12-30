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

type MultipleScrollSelectionFormRectPaintable struct {
    Paintable
    MultipleScrollSelectionForm *MultipleScrollSelectionHorizontalForm
}


func (this *MultipleScrollSelectionFormRectPaintable) initFields() {
    
}


func NewMultipleScrollSelectionFormRectPaintable(multipleScrollSelectionForm *MultipleScrollSelectionHorizontalForm) *MultipleScrollSelectionFormRectPaintable {
javaObject := new(MultipleScrollSelectionFormRectPaintable)
 return JavaInit_NewMultipleScrollSelectionFormRectPaintable(javaObject, javaObject, multipleScrollSelectionForm) }
func JavaInit_NewMultipleScrollSelectionFormRectPaintable(this *MultipleScrollSelectionFormRectPaintable, javaSelf any, multipleScrollSelectionForm *MultipleScrollSelectionHorizontalForm) *MultipleScrollSelectionFormRectPaintable {
    
    JavaInit_NewPaintable(&this.Paintable, javaSelf)
    this.initFields()
        this.MultipleScrollSelectionForm = multipleScrollSelectionForm
    return this
}


func (this *MultipleScrollSelectionFormRectPaintable) Paint(graphics IGraphics) {
graphics = JavaDesktopDynamic(graphics)

        this.MultipleScrollSelectionForm.FillRect(graphics)
}

