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

type BasicTextEmailHelper struct {
    TagHelper
    AbeClientInformation AbeClientInformationInterface
    HashMap *HashMap
    PageContext *PageContext
}


func (this *BasicTextEmailHelper) initFields() {
    this.AbeClientInformation = ServiceClientInformationInterfaceFactory_GetInstance()
    
    
}


func NewBasicTextEmailHelper(hashMap *HashMap, pageContext *PageContext) *BasicTextEmailHelper {
    this := &BasicTextEmailHelper{}
    this.TagHelper = *NewTagHelper()
    this.initFields()
        this.PageContext = pageContext
        this.HashMap = hashMap
    return this
}


// throws Exception
func (this *BasicTextEmailHelper) Send() {
        var adminEmailSubject string = func() string { value := any(this.HashMap.Get("Subject")); if value == nil { var zero string; return zero }; return value.(string) }(); _ = adminEmailSubject
        var adminEmailTextBody string = func() string { value := any(this.HashMap.Get("Body")); if value == nil { var zero string; return zero }; return value.(string) }(); _ = adminEmailTextBody
        var adminBasicEmailInfo IBasicEmailInfo = func() IBasicEmailInfo { value := any(NewAdminEmailInfo(adminEmailSubject, adminEmailTextBody)); if value == nil { var zero IBasicEmailInfo; return zero }; return value.(IBasicEmailInfo) }(); _ = adminBasicEmailInfo
        var adminEmailInfo *EmailInfo = NewEmailInfo(adminBasicEmailInfo); _ = adminEmailInfo
        var adminUserEmailEventHandler *UserEmailEventHandler = AdminUserEmailEventHandlerSingletons_GetInstance().GetInstance(this.AbeClientInformation, UserEmailEventNameData_INSTALLER); _ = adminUserEmailEventHandler
        adminUserEmailEventHandler.ReceiveEmailInfo(UserEmailEventNameData_INSTALLER, adminEmailInfo)
}

