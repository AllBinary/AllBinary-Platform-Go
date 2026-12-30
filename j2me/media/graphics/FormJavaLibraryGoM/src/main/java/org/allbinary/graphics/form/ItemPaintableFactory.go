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

type ItemPaintableFactory struct {
javaDesktopSelf any

    ItemPaintable
}

// The Java class ItemPaintableFactory has subclasses so its variables are this interface
type IItemPaintableFactory interface {
    IItemPaintable
    ItemPaintableFactory_() *ItemPaintableFactory
    GetInstanceItemPaintable(paintableForm IPaintableForm) IItemPaintable
}

func (this *ItemPaintableFactory) ItemPaintableFactory_() *ItemPaintableFactory {
    return this
}

var ItemPaintableFactory_Instance IItemPaintableFactory 

func NewItemPaintableFactory() *ItemPaintableFactory {
javaObject := new(ItemPaintableFactory)
 return JavaInit_NewItemPaintableFactory(javaObject, javaObject) }
func JavaInit_NewItemPaintableFactory(this *ItemPaintableFactory, javaSelf any) *ItemPaintableFactory {
this.javaDesktopSelf = javaSelf

ItemPaintableFactory_EnsureInitialized()

    
    JavaInit_NewItemPaintable(&this.ItemPaintable, javaSelf)
    return this
}


func ItemPaintableFactory_GetInstance() IItemPaintableFactory {
ItemPaintableFactory_EnsureInitialized()

        return (*ItemPaintableFactory_Instance_Access())
}


// throws Exception
func (this *ItemPaintableFactory) GetInstanceItemPaintable(paintableForm IPaintableForm) IItemPaintable {
paintableForm = JavaDesktopDynamic(paintableForm)

        return (*ItemPaintableFactory_Instance_Access())
}


var ItemPaintableFactory_classInit JavaClassInit
func ItemPaintableFactory_EnsureInitialized() {
ItemPaintableFactory_classInit.Ensure(func() {
ItemPaintableFactory_Instance = NewItemPaintableFactory()
})
}
func ItemPaintableFactory_Instance_Access() *IItemPaintableFactory { ItemPaintableFactory_EnsureInitialized(); return &ItemPaintableFactory_Instance }

func (this *ItemPaintableFactory) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ItemPaintableFactory) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
