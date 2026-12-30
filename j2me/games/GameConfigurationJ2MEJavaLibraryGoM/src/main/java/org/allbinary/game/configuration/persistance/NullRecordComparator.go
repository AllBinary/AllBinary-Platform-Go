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

type NullRecordComparator struct {
}

// Implements RecordComparator

var NullRecordComparator_NULL_RECORD_COMPARATOR *NullRecordComparator 

func NewNullRecordComparator() *NullRecordComparator {
javaObject := new(NullRecordComparator)
 return JavaInit_NewNullRecordComparator(javaObject, javaObject) }
func JavaInit_NewNullRecordComparator(this *NullRecordComparator, javaSelf any) *NullRecordComparator {
NullRecordComparator_EnsureInitialized()

    
    return this
}


func (this *NullRecordComparator) Compare(rec1 []int8, rec2 []int8) int {
        return 0
}


var NullRecordComparator_classInit JavaClassInit
func NullRecordComparator_EnsureInitialized() {
NullRecordComparator_classInit.Ensure(func() {
NullRecordComparator_NULL_RECORD_COMPARATOR = NewNullRecordComparator()
})
}
func NullRecordComparator_NULL_RECORD_COMPARATOR_Access() **NullRecordComparator { NullRecordComparator_EnsureInitialized(); return &NullRecordComparator_NULL_RECORD_COMPARATOR }
