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

type NullRecordStore struct {
    RecordStore
}

var NullRecordStore_NULL_RECORD_STORE *NullRecordStore 

func NewNullRecordStore() *NullRecordStore {
javaObject := new(NullRecordStore)
 return JavaInit_NewNullRecordStore(javaObject, javaObject) }
func JavaInit_NewNullRecordStore(this *NullRecordStore, javaSelf any) *NullRecordStore {
NullRecordStore_EnsureInitialized()

    
    JavaInit_NewRecordStore(&this.RecordStore, javaSelf)
    return this
}


var NullRecordStore_classInit JavaClassInit
func NullRecordStore_EnsureInitialized() {
NullRecordStore_classInit.Ensure(func() {
NullRecordStore_NULL_RECORD_STORE = NewNullRecordStore()
})
}
func NullRecordStore_NULL_RECORD_STORE_Access() **NullRecordStore { NullRecordStore_EnsureInitialized(); return &NullRecordStore_NULL_RECORD_STORE }
