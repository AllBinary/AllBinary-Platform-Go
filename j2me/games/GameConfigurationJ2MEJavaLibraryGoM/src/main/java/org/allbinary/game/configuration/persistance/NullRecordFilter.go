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

type NullRecordFilter struct {
}

// Implements RecordFilter

var NullRecordFilter_NULL_RECORD_FILTER *NullRecordFilter 

func NewNullRecordFilter() *NullRecordFilter {
javaObject := new(NullRecordFilter)
 return JavaInit_NewNullRecordFilter(javaObject, javaObject) }
func JavaInit_NewNullRecordFilter(this *NullRecordFilter, javaSelf any) *NullRecordFilter {
NullRecordFilter_EnsureInitialized()

    
    return this
}


func (this *NullRecordFilter) Matches(candidate []int8) bool {
        return true
}


var NullRecordFilter_classInit JavaClassInit
func NullRecordFilter_EnsureInitialized() {
NullRecordFilter_classInit.Ensure(func() {
NullRecordFilter_NULL_RECORD_FILTER = NewNullRecordFilter()
})
}
func NullRecordFilter_NULL_RECORD_FILTER_Access() **NullRecordFilter { NullRecordFilter_EnsureInitialized(); return &NullRecordFilter_NULL_RECORD_FILTER }
