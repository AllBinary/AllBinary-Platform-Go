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

type ScrollSelectionFormHorizontalDx struct {
    ItemIndexDx
    ScrollSelectionForm IScrollSelectionForm
}


func (this *ScrollSelectionFormHorizontalDx) initFields() {
    
}


func NewScrollSelectionFormHorizontalDx(scrollSelectionForm IScrollSelectionForm) *ScrollSelectionFormHorizontalDx {
scrollSelectionForm = JavaDesktopDynamic(scrollSelectionForm)

javaObject := new(ScrollSelectionFormHorizontalDx)
 return JavaInit_NewScrollSelectionFormHorizontalDx(javaObject, javaObject, scrollSelectionForm) }
func JavaInit_NewScrollSelectionFormHorizontalDx(this *ScrollSelectionFormHorizontalDx, javaSelf any, scrollSelectionForm IScrollSelectionForm) *ScrollSelectionFormHorizontalDx {
scrollSelectionForm = JavaDesktopDynamic(scrollSelectionForm)

    
    JavaInit_NewItemIndexDx(&this.ItemIndexDx, javaSelf)
    this.initFields()
        this.ScrollSelectionForm = scrollSelectionForm
    return this
}


// throws Exception
func (this *ScrollSelectionFormHorizontalDx) GetDx(index int, item IABCustomItem, dx int, dy int) int {
item = JavaDesktopDynamic(item)

        return this.ScrollSelectionForm.GetSelectedIndexForPointHorizontalDx(index, item, dx, dy)
}

