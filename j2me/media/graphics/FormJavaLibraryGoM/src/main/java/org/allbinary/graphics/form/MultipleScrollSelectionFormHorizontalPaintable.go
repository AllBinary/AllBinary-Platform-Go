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

type MultipleScrollSelectionFormHorizontalPaintable struct {
    ItemIndexPaintable
    MultipleScrollSelectionForm *MultipleScrollSelectionHorizontalForm
}


func (this *MultipleScrollSelectionFormHorizontalPaintable) initFields() {
    
}


func NewMultipleScrollSelectionFormHorizontalPaintable(multipleScrollSelectionForm *MultipleScrollSelectionHorizontalForm) *MultipleScrollSelectionFormHorizontalPaintable {
javaObject := new(MultipleScrollSelectionFormHorizontalPaintable)
 return JavaInit_NewMultipleScrollSelectionFormHorizontalPaintable(javaObject, javaObject, multipleScrollSelectionForm) }
func JavaInit_NewMultipleScrollSelectionFormHorizontalPaintable(this *MultipleScrollSelectionFormHorizontalPaintable, javaSelf any, multipleScrollSelectionForm *MultipleScrollSelectionHorizontalForm) *MultipleScrollSelectionFormHorizontalPaintable {
    
    JavaInit_NewItemIndexPaintable(&this.ItemIndexPaintable, javaSelf)
    this.initFields()
        this.MultipleScrollSelectionForm = multipleScrollSelectionForm
    return this
}


// throws Exception
func (this *MultipleScrollSelectionFormHorizontalPaintable) Paint(graphics IGraphics, index int, item IABCustomItem, dx int, dy int) int {
graphics = JavaDesktopDynamic(graphics)

item = JavaDesktopDynamic(item)

        return this.MultipleScrollSelectionForm.PaintHorizontal(graphics, index, item, dx, dy)
}

