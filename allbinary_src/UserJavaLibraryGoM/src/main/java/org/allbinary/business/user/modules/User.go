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

type User struct {
    LogUtil *LogUtil
    UserName string
    PrefixName string
    FirstName string
    LastName string
    MiddleName string
    SuffixName string
    Company string
    PositionAtCompany string
    MainEmail string
    SecondaryEmail string
    HomePhone string
    CellPhone string
    WorkPhone string
    OtherContact string
    ElectronicDevice string
    Fax string
    Role IUserRole
    Encryption string
    Secret string
    Password *Password
    Enable string
    Permissions string
    UserConfigurationInterface UserConfigurationInterface
}

// Implements UserInterface

// The Java class User has subclasses so its variables are this interface
type IUser interface {
    User_() *User
    GetFormData(userHashMap *HashMap)
    IsValid() bool
    ValidationInfo() string
    SetUserName(value string)
    SetPrefixName(value string)
    SetFirstName(value string)
    SetLastName(value string)
    SetMiddleName(value string)
    SetSuffixName(value string)
    SetCompany(value string)
    SetPositionAtCompany(value string)
    SetMainEmail(value string)
    SetSecondaryEmail(value string)
    SetHomePhone(value string)
    SetCellPhone(value string)
    SetWorkPhone(value string)
    SetOtherContact(value string)
    SetElectronicContact(value string)
    SetFax(value string)
    SetRole(role IUserRole)
    SetPermissions(value string)
    SetEncryption(value string)
    SetSecret(value string)
    SetPassword(value string)
    Enable()
    Disable()
    SetEnable(enable string)
    GetUserName() string
    GetPrefixName() string
    GetFirstName() string
    GetLastName() string
    GetMiddleName() string
    GetSuffixName() string
    GetCompany() string
    GetPositionAtCompany() string
    GetMainEmail() string
    GetSecondaryEmail() string
    GetHomePhone() string
    GetCellPhone() string
    GetWorkPhone() string
    GetOtherContact() string
    GetElectronicContact() string
    GetFax() string
    GetRole() IUserRole
    GetPermissions() string
    GetEncryption() string
    GetSecret() string
    GetPassword() string
    ToVector() IBasicArrayList
    ToHashMap() *HashMap
    ToPasswordHashMap() *HashMap
    ValidateSession(weblisketSession WeblisketSessionInterface)
    UpdateSession(weblisketSession WeblisketSessionInterface)
    IsSessionValid() bool
    GetKey() any
    ToValidationInfoDoc() *Document
    ToValidationInfoNode(document *Document) *Node
    GetUserConfigurationInterface() UserConfigurationInterface
    SetUserConfigurationInterface(userConfigurationInterface UserConfigurationInterface)
}

func (this *User) User_() *User {
    return this
}


func (this *User) initFields() {
    this.LogUtil = LogUtil_GetInstance()
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
    
}




// Java overloads of new User
func NewUser(args ...any) *User {
    for pass := 0; pass < 2; pass++ {
        if len(args) == 0 {
            return NewUser_1()
        }
        if len(args) == 1 && Java_IsArg[*HttpServletRequest](args[0], pass) {
            return NewUser_2(Java_Arg[*HttpServletRequest](args[0]))
        }
        if len(args) == 1 && Java_IsArg[*HashMap](args[0], pass) {
            return NewUser_3(Java_Arg[*HashMap](args[0]))
        }
    }
    panic("No Java overload of new User for the arguments")
}
func NewUser_1() *User {
    this := &User{}
    this.initFields()
        this.UserConfigurationInterface = UserConfigurationInterfaceFactory_GetInstance()
        this.Password = NewPassword(StringUtil_GetInstance().EMPTY_STRING)
    return this
}


func NewUser_2(request *HttpServletRequest) *User {
    this := &User{}
    this.initFields()
        this.GetFormData(NewRequestParams(request).ToHashMap())
        this.UserConfigurationInterface = UserConfigurationInterfaceFactory_GetInstance(this.GetRole())
    return this
}


func NewUser_3(userHashMap *HashMap) *User {
    this := &User{}
    this.initFields()
        this.GetFormData(userHashMap)
        this.UserConfigurationInterface = UserConfigurationInterfaceFactory_GetInstance(this.GetRole())
    return this
}


// throws Exception
func (this *User) GetFormData(userHashMap *HashMap) {
        this.UserName = NewUserName(userHashMap).Get()
        var stringUtil *StringUtil = StringUtil_GetInstance(); _ = stringUtil
        var passwordString string = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_PASSWORD)); if value == nil { var zero string; return zero }; return value.(string) }()); _ = passwordString
        var stringValidationUtil *StringValidationUtil = StringValidationUtil_GetInstance(); _ = stringValidationUtil
        if stringValidationUtil.IsEmpty(this.UserName) && stringValidationUtil.IsEmpty(passwordString) {
            this.UserName = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(WeblisketSessionData_REMOVABLEUSERNAME)); if value == nil { var zero string; return zero }; return value.(string) }())
            passwordString = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(WeblisketSessionData_REMOVABLEPASSWORD)); if value == nil { var zero string; return zero }; return value.(string) }())
        }
        var encryption string = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(EntryData_GetInstance().ENCRYPTION)); if value == nil { var zero string; return zero }; return value.(string) }()); _ = encryption
        var secret string = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_SECRET)); if value == nil { var zero string; return zero }; return value.(string) }()); _ = secret
        this.Password = NewPassword(passwordString)
        this.PrefixName = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_PREFIXNAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.FirstName = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_FIRSTNAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.LastName = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_LASTNAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.MiddleName = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_MIDDLENAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.SuffixName = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_SUFFIXNAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.Company = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_COMPANY)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.PositionAtCompany = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_POSITIONATCOMPANY)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.MainEmail = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_MAINEMAIL)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.SecondaryEmail = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_SECONDARYEMAIL)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.HomePhone = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_HOMEPHONE)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.CellPhone = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_CELLPHONE)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.WorkPhone = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_WORKPHONE)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.OtherContact = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_OTHERCONTACT)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.ElectronicDevice = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_ELECTRONICDEVICE)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.Fax = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_FAX)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.Role = UserRoleB_GetRole(func() string { value := any(userHashMap.Get(UserRoleData_NAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        this.Permissions = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(UserData_PERMISSIONS)); if value == nil { var zero string; return zero }; return value.(string) }())
        if !stringValidationUtil.IsEmpty(this.Permissions) && strings.Compare(this.Permissions, StoreFrontData_GetInstance().NAME) == 0 {
            this.Permissions = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(StoreFrontData_GetInstance().NAME)); if value == nil { var zero string; return zero }; return value.(string) }())
        } else if this.Permissions == "" {
            this.Permissions = "No Permissions"
        }
        this.Enable = stringUtil.GetNonNull(func() string { value := any(userHashMap.Get(EntryData_GetInstance().ENABLE)); if value == nil { var zero string; return zero }; return value.(string) }())
}


func (this *User) IsValid() bool {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 bool) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().VALIDATIONERROR) {
                var commonStrings *CommonStrings = CommonStrings_GetInstance(); _ = commonStrings
                this.LogUtil.Put("Failed to validate form", this, commonStrings.IS_VALID, e)
            }
            tryControl1, tryResult1 = 1, false; return
                }
            }()
            var valid bool = true; _ = valid
            if !UserName_GetInstance().IsValid(this.UserName) {
                valid = false
            }
            if !this.Password.IsValid() {
                valid = false
            }
            var stringValidationUtil *StringValidationUtil = StringValidationUtil_GetInstance(); _ = stringValidationUtil
            if !stringValidationUtil.IsValidRequired(this.FirstName, 1, UserData_MAXLEN) {
                valid = false
            }
            if !stringValidationUtil.IsValidRequired(this.LastName, 1, UserData_MAXLEN) {
                valid = false
            }
            if !stringValidationUtil.IsValidRequired(this.MainEmail, 1, UserData_MAXLEN) || strings.Index(this.MainEmail, string("@")) == -1 {
                valid = false
            }
            tryControl1, tryResult1 = 1, valid; return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *User) ValidationInfo() string {
        if tryControl1, tryResult1 := func() (tryControl1 int, tryResult1 string) {
            defer func() {
                if recovered := recover(); recovered != nil {
                    e := Java_ToError(recovered)
                    _ = e
            if org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypes.LOGGING.Contains(org_Allbinary.Logic.Communication.Log.Config.Type.LogConfigTypeFactory.GetInstance().SQLTAGSERROR) {
                this.LogUtil.Put("Failed to generate validation error info", this, "validationInfo()", e)
            }
            tryControl1, tryResult1 = 1, "Error Validating Form"; return
                }
            }()
            var stringValidationUtil *StringValidationUtil = StringValidationUtil_GetInstance(); _ = stringValidationUtil
            var stringBuffer *StringMaker = NewStringMaker(); _ = stringBuffer
            stringBuffer.Append(UserName_GetValidationInfo(this.UserName))
            stringBuffer.Append(this.Password.GetValidationInfo())
            if !stringValidationUtil.IsValidRequired(this.FirstName, 1, UserData_MAXLEN) {
                stringBuffer.Append("Please enter a valid First Name.<br />")
            }
            if !stringValidationUtil.IsValidRequired(this.LastName, 1, UserData_MAXLEN) {
                stringBuffer.Append("Please enter a valid Last Name.<br />")
            }
            if !stringValidationUtil.IsValidRequired(this.MainEmail, 1, UserData_MAXLEN) || strings.Index(this.MainEmail, string("@")) == -1 {
                stringBuffer.Append("Please enter a valid email address.<br />")
            }
            tryControl1, tryResult1 = 1, fmt.Sprint(stringBuffer); return
            return
        }(); tryControl1 == 1 {
            return tryResult1
        }
        panic("unreachable")
}


func (this *User) SetUserName(value string) {
        this.UserName = value
}


func (this *User) SetPrefixName(value string) {
        this.PrefixName = value
}


func (this *User) SetFirstName(value string) {
        this.FirstName = value
}


func (this *User) SetLastName(value string) {
        this.LastName = value
}


func (this *User) SetMiddleName(value string) {
        this.MiddleName = value
}


func (this *User) SetSuffixName(value string) {
        this.SuffixName = value
}


func (this *User) SetCompany(value string) {
        this.Company = value
}


func (this *User) SetPositionAtCompany(value string) {
        this.PositionAtCompany = value
}


func (this *User) SetMainEmail(value string) {
        this.MainEmail = value
}


func (this *User) SetSecondaryEmail(value string) {
        this.SecondaryEmail = value
}


func (this *User) SetHomePhone(value string) {
        this.HomePhone = value
}


func (this *User) SetCellPhone(value string) {
        this.CellPhone = value
}


func (this *User) SetWorkPhone(value string) {
        this.WorkPhone = value
}


func (this *User) SetOtherContact(value string) {
        this.OtherContact = value
}


func (this *User) SetElectronicContact(value string) {
        this.ElectronicDevice = value
}


func (this *User) SetFax(value string) {
        this.Fax = value
}


func (this *User) SetRole(role IUserRole) {
        this.Role = role
}


func (this *User) SetPermissions(value string) {
        this.Permissions = value
}


func (this *User) SetEncryption(value string) {
        this.Encryption = value
}


func (this *User) SetSecret(value string) {
        this.Secret = value
}


func (this *User) SetPassword(value string) {
        this.Password.Set(value)
}


func (this *User) Enable() {
        this.SetEnable("Yes")
}


func (this *User) Disable() {
        this.SetEnable("No")
}


func (this *User) SetEnable(enable string) {
        this.Enable = enable
}


func (this *User) GetUserName() string {
        return this.UserName
}


func (this *User) GetPrefixName() string {
        return this.PrefixName
}


func (this *User) GetFirstName() string {
        return this.FirstName
}


func (this *User) GetLastName() string {
        return this.LastName
}


func (this *User) GetMiddleName() string {
        return this.MiddleName
}


func (this *User) GetSuffixName() string {
        return this.SuffixName
}


func (this *User) GetCompany() string {
        return this.Company
}


func (this *User) GetPositionAtCompany() string {
        return this.PositionAtCompany
}


func (this *User) GetMainEmail() string {
        return this.MainEmail
}


func (this *User) GetSecondaryEmail() string {
        return this.SecondaryEmail
}


func (this *User) GetHomePhone() string {
        return this.HomePhone
}


func (this *User) GetCellPhone() string {
        return this.CellPhone
}


func (this *User) GetWorkPhone() string {
        return this.WorkPhone
}


func (this *User) GetOtherContact() string {
        return this.OtherContact
}


func (this *User) GetElectronicContact() string {
        return this.ElectronicDevice
}


func (this *User) GetFax() string {
        return this.Fax
}


func (this *User) GetRole() IUserRole {
        return this.Role
}


func (this *User) GetPermissions() string {
        return this.Permissions
}


func (this *User) GetEncryption() string {
        return this.Encryption
}


func (this *User) GetSecret() string {
        return this.Secret
}


func (this *User) GetPassword() string {
        return this.Password.Get()
}


// throws Exception
func (this *User) ToVector() IBasicArrayList {
        var values IBasicArrayList = NewBasicArrayListD(); _ = values
        values.Add(this.UserName)
        values.Add(this.PrefixName)
        values.Add(this.FirstName)
        values.Add(this.LastName)
        values.Add(this.MiddleName)
        values.Add(this.SuffixName)
        values.Add(this.Company)
        values.Add(this.PositionAtCompany)
        values.Add(this.MainEmail)
        values.Add(this.SecondaryEmail)
        values.Add(this.HomePhone)
        values.Add(this.CellPhone)
        values.Add(this.WorkPhone)
        values.Add(this.OtherContact)
        values.Add(this.ElectronicDevice)
        values.Add(this.Fax)
        values.Add(fmt.Sprint(this.GetRole()))
        var userConfigurationDomDocumentMapping *UserConfigurationDomDocumentMapping = NewUserConfigurationDomDocumentMapping(this.GetUserConfigurationInterface()); _ = userConfigurationDomDocumentMapping
        values.Add(userConfigurationDomDocumentMapping.ToDomDocumentString())
        values.Add(this.Permissions)
        values.AddAllList(this.Password.ToVector(this.Secret))
        values.Add(this.Enable)
        var calendar *Calendar = Calendar_GetInstance(); _ = calendar
        var time string = fmt.Sprint(int64(calendar.GetTimeInMillis())); _ = time
        values.Add(time)
        values.Add(time)
        return values
}


// throws Exception
func (this *User) ToHashMap() *HashMap {
        var values *HashMap = StdUtil_GetInstance().CreateHashMap(); _ = values
        values.Put(UserData_USERNAME, this.UserName)
        values.Put(UserData_PREFIXNAME, this.PrefixName)
        values.Put(UserData_FIRSTNAME, this.FirstName)
        values.Put(UserData_LASTNAME, this.LastName)
        values.Put(UserData_MIDDLENAME, this.MiddleName)
        values.Put(UserData_SUFFIXNAME, this.SuffixName)
        values.Put(UserData_COMPANY, this.Company)
        values.Put(UserData_POSITIONATCOMPANY, this.PositionAtCompany)
        values.Put(UserData_MAINEMAIL, this.MainEmail)
        values.Put(UserData_SECONDARYEMAIL, this.SecondaryEmail)
        values.Put(UserData_HOMEPHONE, this.HomePhone)
        values.Put(UserData_CELLPHONE, this.CellPhone)
        values.Put(UserData_WORKPHONE, this.WorkPhone)
        values.Put(UserData_OTHERCONTACT, this.OtherContact)
        values.Put(UserData_ELECTRONICDEVICE, this.ElectronicDevice)
        values.Put(UserData_FAX, this.Fax)
        if this.GetRole() != nil {
            values.Put(UserRoleData_NAME, fmt.Sprint(this.GetRole()))
        }
        var userConfigurationDomDocumentMapping *UserConfigurationDomDocumentMapping = NewUserConfigurationDomDocumentMapping(this.GetUserConfigurationInterface()); _ = userConfigurationDomDocumentMapping
        values.Put(UserData_CONFIGURATION, userConfigurationDomDocumentMapping.ToDomDocumentString())
        values.Put(UserData_PERMISSIONS, this.Permissions)
        values.PutAll(this.Password.ToHashMap(this.Secret))
        values.Put(EntryData_GetInstance().ENABLE, this.Enable)
        var calendar *Calendar = Calendar_GetInstance(); _ = calendar
        var time string = fmt.Sprint(int64(calendar.GetTimeInMillis())); _ = time
        values.Put(EntryData_GetInstance().LASTMODIFIED, time)
        return values
}


func (this *User) ToPasswordHashMap() *HashMap {
        return this.Password.ToHashMap(this.Secret)
}


func (this *User) ValidateSession(weblisketSession WeblisketSessionInterface) {
        weblisketSession.SetAuthenticated()
        weblisketSession.SetRole(this.GetRole())
        weblisketSession.SetUserName(this.GetUserName())
}


func (this *User) UpdateSession(weblisketSession WeblisketSessionInterface) {
}


func (this *User) IsSessionValid() bool {
        return true
}


// throws Exception
func (this *User) GetKey() any {
        return func() any { value := any(this.UserName); if value == nil { var zero any; return zero }; return value.(any) }()
}


func (this *User) ToValidationInfoDoc() *Document {
        return nil
}


func (this *User) ToValidationInfoNode(document *Document) *Node {
        return nil
}


func (this *User) GetUserConfigurationInterface() UserConfigurationInterface {
        return this.UserConfigurationInterface
}


func (this *User) SetUserConfigurationInterface(userConfigurationInterface UserConfigurationInterface) {
        this.UserConfigurationInterface = userConfigurationInterface
}

