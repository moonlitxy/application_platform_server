package tests

import (
	"application_operation_platform/utilsTools/pwd"
	"testing"
)

func TestCreatePassword(t *testing.T) {
	hashPwd, _ := pwd.GenerateFromPassword("111")
	t.Logf("hashPwd: [%s]", hashPwd)
	// 校验密码
	if !pwd.CompareHashAndPassword(hashPwd, "111") {
		t.Errorf("密码校验失败")
	} else {
		t.Logf("密码校验成功")
	}
}
