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

type PreGameLockableFormPaintableFactory struct {
    ItemPaintableFactory
    LockedIndex int
}


func (this *PreGameLockableFormPaintableFactory) initFields() {
    
}


func NewPreGameLockableFormPaintableFactory(lockedIndex int) *PreGameLockableFormPaintableFactory {
javaObject := new(PreGameLockableFormPaintableFactory)
 return JavaInit_NewPreGameLockableFormPaintableFactory(javaObject, javaObject, lockedIndex) }
func JavaInit_NewPreGameLockableFormPaintableFactory(this *PreGameLockableFormPaintableFactory, javaSelf any, lockedIndex int) *PreGameLockableFormPaintableFactory {
    
    JavaInit_NewItemPaintableFactory(&this.ItemPaintableFactory, javaSelf)
    this.initFields()
        this.LockedIndex = lockedIndex
    return this
}


// throws Exception
func (this *PreGameLockableFormPaintableFactory) GetInstanceItemPaintable(paintableForm IPaintableForm) IItemPaintable {
paintableForm = JavaDesktopDynamic(paintableForm)

        return NewPreGameLockablePaintable(func() IScrollCurrentSelectionForm { value := any(paintableForm); if value == nil { var zero IScrollCurrentSelectionForm; return zero }; return value.(IScrollCurrentSelectionForm) }(), this.LockedIndex)
}
