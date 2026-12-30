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

type TempHorizontalItemIndexDx struct {
    ItemIndexDx
    ScrollCurrentSelectionForm IScrollCurrentSelectionForm
}


func (this *TempHorizontalItemIndexDx) initFields() {
    
}


func NewTempHorizontalItemIndexDx(scrollCurrentSelectionForm IScrollCurrentSelectionForm) *TempHorizontalItemIndexDx {
scrollCurrentSelectionForm = JavaDesktopDynamic(scrollCurrentSelectionForm)

javaObject := new(TempHorizontalItemIndexDx)
 return JavaInit_NewTempHorizontalItemIndexDx(javaObject, javaObject, scrollCurrentSelectionForm) }
func JavaInit_NewTempHorizontalItemIndexDx(this *TempHorizontalItemIndexDx, javaSelf any, scrollCurrentSelectionForm IScrollCurrentSelectionForm) *TempHorizontalItemIndexDx {
scrollCurrentSelectionForm = JavaDesktopDynamic(scrollCurrentSelectionForm)

    
    JavaInit_NewItemIndexDx(&this.ItemIndexDx, javaSelf)
    this.initFields()
        this.ScrollCurrentSelectionForm = scrollCurrentSelectionForm
    return this
}


// throws Exception
func (this *TempHorizontalItemIndexDx) GetDx(index int, item IABCustomItem, dx int, dy int) int {
item = JavaDesktopDynamic(item)

        return this.ScrollCurrentSelectionForm.GetXTempHorizontalForm(index, item, dx, dy)
}

