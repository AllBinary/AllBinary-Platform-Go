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

type AllBinaryLayerCircularPool struct {
javaDesktopSelf any

    BaseCircularPool
}

// The Java class AllBinaryLayerCircularPool has subclasses so its variables are this interface
type IAllBinaryLayerCircularPool interface {
    IBaseCircularPool
    AllBinaryLayerCircularPool_() *AllBinaryLayerCircularPool
    InitAllBinaryLayerCircularPool(allbinaryLayerFactoryInterface AllBinaryLayerFactoryInterface, total int)
}

func (this *AllBinaryLayerCircularPool) AllBinaryLayerCircularPool_() *AllBinaryLayerCircularPool {
    return this
}



func NewAllBinaryLayerCircularPool() *AllBinaryLayerCircularPool {
javaObject := new(AllBinaryLayerCircularPool)
 return JavaInit_NewAllBinaryLayerCircularPool(javaObject, javaObject) }
func JavaInit_NewAllBinaryLayerCircularPool(this *AllBinaryLayerCircularPool, javaSelf any) *AllBinaryLayerCircularPool {
this.javaDesktopSelf = javaSelf

    
    JavaInit_NewBaseCircularPool(&this.BaseCircularPool, javaSelf)
    return this
}


// throws Exception
func (this *AllBinaryLayerCircularPool) InitAllBinaryLayerCircularPool(allbinaryLayerFactoryInterface AllBinaryLayerFactoryInterface, total int) {
allbinaryLayerFactoryInterface = JavaDesktopDynamic(allbinaryLayerFactoryInterface)

        this.CircularIndexUtil = CircularIndexUtil_CreateInstance(total)
        this.OBJECT_ARRAY = make([]any, total)
        for localIndex := int(0); localIndex < total; localIndex++ {
            this.OBJECT_ARRAY[localIndex] = allbinaryLayerFactoryInterface.GetInstance()
        }
}

func (this *AllBinaryLayerCircularPool) JavaDesktopReceiver() any { if this==nil {return nil}; return this.javaDesktopSelf }
func (this *AllBinaryLayerCircularPool) JavaDesktopSetSelf(self any) { this.javaDesktopSelf = self }
