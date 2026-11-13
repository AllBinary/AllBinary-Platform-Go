/*
 * 
 * AllBinary Open License Version 1 
 * Copyright (c) 2026 AllBinary 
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

type BasicUserRoles struct {
    RoleVector IBasicArrayList
}

var BasicUserRoles_Instance *BasicUserRoles = NewBasicUserRoles()

func (this *BasicUserRoles) initFields() {
    this.RoleVector = NewBasicArrayListD()
}

func NewBasicUserRoles() *BasicUserRoles {
    this := &BasicUserRoles{}
    this.initFields()
    return this
}


func BasicUserRoles_GetInstance() *BasicUserRoles {
        return BasicUserRoles_Instance
}


// throws Exception
func (this *BasicUserRoles) GetRole(role string) *BasicUserRole {
        var roleVector IBasicArrayList = this.GetAll(); _ = roleVector
        var size int = roleVector.Size(); _ = size
        for index := int(0); index < size; index++ {
            var userRole *BasicUserRole = func() *BasicUserRole { value := any(roleVector.Get(index)); if value == nil { var zero *BasicUserRole; return zero }; return value.(*BasicUserRole) }(); _ = userRole
            if strings.Compare(role, fmt.Sprint(userRole)) == 0 {
                return userRole
            }
        }
        panic(errors.New(fmt.Sprint("Unable to get role - Unknown Role")))
}


func (this *BasicUserRoles) GetAll() IBasicArrayList {
        return this.RoleVector
}

