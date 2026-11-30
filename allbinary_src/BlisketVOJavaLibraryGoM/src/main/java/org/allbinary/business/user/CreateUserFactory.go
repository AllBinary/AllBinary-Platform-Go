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

type CreateUserFactory struct {
}



func NewCreateUserFactory() *CreateUserFactory {
    this := &CreateUserFactory{}
    return this
}


// throws Exception
func CreateUserFactory_GetInstance(hashMap *HashMap) UserInterface {
        if hashMap != nil {
            var roleString string = func() string { value := any(hashMap.Get(UserRoleData_NAME)); if value == nil { var zero string; return zero }; return value.(string) }(); _ = roleString
            if !StringValidationUtil_GetInstance().IsEmpty(roleString) {
                var role IUserRole = UserRoleB_GetRole(roleString); _ = role
                return role.GetUserFactory().GetInstance(hashMap)
            } else {
                panic(errors.New(fmt.Sprint("No Role Specified")))
            }
        } else {
            panic(errors.New(fmt.Sprint("Null HashMap")))
        }
    panic("unreachable")
}

