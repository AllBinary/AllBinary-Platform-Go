/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2025 AllBinary 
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

type ItemIndexPaintable struct {
javaDesktopSelf any

}

// The Java class ItemIndexPaintable has subclasses so its variables are this interface
type IItemIndexPaintable interface {
    ItemIndexPaintable_() *ItemIndexPaintable
    Paint(graphics IGraphics, index int, item IABCustomItem, dx int, dy int) int
}

func (this *ItemIndexPaintable) ItemIndexPaintable_() *ItemIndexPaintable {
    return this
}

var ItemIndexPaintable_Instance IItemIndexPaintable 

func NewItemIndexPaintable() *ItemIndexPaintable {
javaObject := new(ItemIndexPaintable)
 return JavaInit_NewItemIndexPaintable(javaObject, javaObject) }
func JavaInit_NewItemIndexPaintable(this *ItemIndexPaintable, javaSelf any) *ItemIndexPaintable {
this.javaDesktopSelf = javaSelf

ItemIndexPaintable_EnsureInitialized()

    
    return this
}


func ItemIndexPaintable_GetInstance() IItemIndexPaintable {
ItemIndexPaintable_EnsureInitialized()

        return (*ItemIndexPaintable_Instance_Access())
}


// throws Exception
func (this *ItemIndexPaintable) Paint(graphics IGraphics, index int, item IABCustomItem, dx int, dy int) int {
graphics = JavaDesktopDynamic(graphics)

item = JavaDesktopDynamic(item)

        return 0
}


var ItemIndexPaintable_classInit JavaClassInit
func ItemIndexPaintable_EnsureInitialized() {
ItemIndexPaintable_classInit.Ensure(func() {
ItemIndexPaintable_Instance = NewItemIndexPaintable()
})
}
func ItemIndexPaintable_Instance_Access() *IItemIndexPaintable { ItemIndexPaintable_EnsureInitialized(); return &ItemIndexPaintable_Instance }

func (this *ItemIndexPaintable) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ItemIndexPaintable) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
