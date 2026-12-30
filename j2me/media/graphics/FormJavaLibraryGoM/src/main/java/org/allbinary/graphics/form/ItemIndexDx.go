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

type ItemIndexDx struct {
javaDesktopSelf any

}

// The Java class ItemIndexDx has subclasses so its variables are this interface
type IItemIndexDx interface {
    ItemIndexDx_() *ItemIndexDx
    GetDx(index int, item IABCustomItem, dx int, dy int) int
}

func (this *ItemIndexDx) ItemIndexDx_() *ItemIndexDx {
    return this
}

var ItemIndexDx_Instance IItemIndexDx 

func NewItemIndexDx() *ItemIndexDx {
javaObject := new(ItemIndexDx)
 return JavaInit_NewItemIndexDx(javaObject, javaObject) }
func JavaInit_NewItemIndexDx(this *ItemIndexDx, javaSelf any) *ItemIndexDx {
this.javaDesktopSelf = javaSelf

ItemIndexDx_EnsureInitialized()

    
    return this
}


func ItemIndexDx_GetInstance() IItemIndexDx {
ItemIndexDx_EnsureInitialized()

        return (*ItemIndexDx_Instance_Access())
}


// throws Exception
func (this *ItemIndexDx) GetDx(index int, item IABCustomItem, dx int, dy int) int {
item = JavaDesktopDynamic(item)

        return 0
}


var ItemIndexDx_classInit JavaClassInit
func ItemIndexDx_EnsureInitialized() {
ItemIndexDx_classInit.Ensure(func() {
ItemIndexDx_Instance = NewItemIndexDx()
})
}
func ItemIndexDx_Instance_Access() *IItemIndexDx { ItemIndexDx_EnsureInitialized(); return &ItemIndexDx_Instance }

func (this *ItemIndexDx) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *ItemIndexDx) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
