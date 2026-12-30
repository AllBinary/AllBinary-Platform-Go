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

type PreGameScrollSelectionForm struct {
    ScrollCurrentSelectionForm
}



func NewPreGameScrollSelectionForm(title string, items []IABCustomItem, formPaintableFactory IItemPaintableFactory, backgroundBasicColor *BasicColor, foregroundBasicColor *BasicColor) *PreGameScrollSelectionForm {
formPaintableFactory = JavaDesktopDynamic(formPaintableFactory)

javaObject := new(PreGameScrollSelectionForm)
 return JavaInit_NewPreGameScrollSelectionForm(javaObject, javaObject, title, items, formPaintableFactory, backgroundBasicColor, foregroundBasicColor) }
func JavaInit_NewPreGameScrollSelectionForm(this *PreGameScrollSelectionForm, javaSelf any, title string, items []IABCustomItem, formPaintableFactory IItemPaintableFactory, backgroundBasicColor *BasicColor, foregroundBasicColor *BasicColor) *PreGameScrollSelectionForm {
formPaintableFactory = JavaDesktopDynamic(formPaintableFactory)

    
        JavaInit_NewScrollCurrentSelectionForm(&this.ScrollCurrentSelectionForm, javaSelf, title, items, formPaintableFactory, 0, 3, false, backgroundBasicColor, foregroundBasicColor)
    return this
}


// throws Exception
func (this *PreGameScrollSelectionForm) Init_Java(rectangle *Rectangle) {
        this.ScrollCurrentSelectionForm.Init(rectangle, FormTypeFactory_GetInstance().TEMP_HORIZONTAL_FORM)
}
