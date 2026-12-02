<script setup lang="tsx">
import md5 from 'js-md5'
const { t, tm } = useI18n()

const saveCommon = inject('saveCommon') as { visible: boolean; title: string; data: { [propName: string]: any } }
const listCommon = inject('listCommon') as { ref: any }

let loginNamePrefix = saveCommon.data.id ? '' : useAdminStore().info.rel_id + ':'
if (saveCommon.data.phone && saveCommon.data.phone.indexOf(':') !== -1) {
    loginNamePrefix = saveCommon.data.phone.split(':')[0] + `:`
} else if (saveCommon.data.email && saveCommon.data.email.indexOf(':') !== -1) {
    loginNamePrefix = saveCommon.data.email.split(':')[0] + `:`
} else if (saveCommon.data.account && saveCommon.data.account.indexOf(':') !== -1) {
    loginNamePrefix = saveCommon.data.account.split(':')[0] + `:`
}
const saveForm = reactive({
    ref: null as any,
    loading: false,
    data: {
        admin_type: 0,
        auth_type: 0,
        gender: 0,
        id_card_gender: 0,
        ...saveCommon.data,
        scene_id: saveCommon.data.scene_id ? saveCommon.data.scene_id : undefined,
        rel_id: saveCommon.data.rel_id ? saveCommon.data.rel_id : undefined,
        phone: saveCommon.data.phone ? (saveCommon.data.phone.indexOf(':') === -1 ? saveCommon.data.phone : saveCommon.data.phone.split(':')[1]) : undefined,
        email: saveCommon.data.email ? (saveCommon.data.email.indexOf(':') === -1 ? saveCommon.data.email : saveCommon.data.email.split(':')[1]) : undefined,
        account: saveCommon.data.account ? (saveCommon.data.account.indexOf(':') === -1 ? saveCommon.data.account : saveCommon.data.account.split(':')[1]) : undefined,
    } as { [propName: string]: any },
    rules: {
        /* scene_id: [
            { required: true, message: t('validation.required') },
            { type: 'string', trigger: 'change', max: 15, message: t('validation.select') },
        ],
        rel_id: [
            // { required: true, message: t('validation.required') },
            { type: 'integer', trigger: 'change', min: 0, max: 4294967295, message: t('validation.select') },
        ],
        admin_type: [{ type: 'enum', trigger: 'change', enum: (tm('admin.admin.status.admin_type') as { value: any; label: string }[]).map((item) => item.value), message: t('validation.select') }], */
        account: [
            {
                required: computed((): boolean => (saveForm.data.phone || saveForm.data.email ? false : true)),
                message: t('validation.required'),
            },
            { type: 'string', trigger: 'blur', max: 20, message: t('validation.max.string', { max: 20 }) },
            { type: 'string', trigger: 'blur', pattern: /^[\p{L}][\p{L}\p{N}_]{3,}$/u, message: t('validation.account') },
        ],
        phone: [
            {
                required: computed((): boolean => (saveForm.data.email || saveForm.data.account ? false : true)),
                message: t('validation.required'),
            },
            { type: 'string', trigger: 'blur', max: 20, message: t('validation.max.string', { max: 20 }) },
            { type: 'string', trigger: 'blur', pattern: /^1[3-9]\d{9}$/, message: t('validation.phone') },
        ],
        email: [
            {
                required: computed((): boolean => (saveForm.data.phone || saveForm.data.account ? false : true)),
                message: t('validation.required'),
            },
            { type: 'string', trigger: 'blur', max: 60, message: t('validation.max.string', { max: 60 }) },
            { type: 'email', trigger: 'blur', message: t('validation.email') },
        ],
        /* auth_type: [{ type: 'enum', trigger: 'change', enum: (tm('admin.admin.status.auth_type') as { value: any; label: string }[]).map((item) => item.value), message: t('validation.select') }],
        openid: [{ type: 'string', trigger: 'blur', max: 60, message: t('validation.max.string', { max: 60 }) }],
        unionid: [{ type: 'string', trigger: 'blur', max: 60, message: t('validation.max.string', { max: 60 }) }], */
        nickname: [{ type: 'string', trigger: 'blur', max: 30, message: t('validation.max.string', { max: 30 }) }],
        avatar: [
            { type: 'string', trigger: 'blur', max: 200, message: t('validation.max.string', { max: 200 }) },
            { type: 'url', trigger: 'change', message: t('validation.upload') },
        ],
        gender: [{ type: 'enum', trigger: 'change', enum: (tm('admin.admin.status.gender') as { value: any; label: string }[]).map((item) => item.value), message: t('validation.select') }],
        birthday: [{ type: 'string', trigger: 'change', message: t('validation.select') }],
        address: [{ type: 'string', trigger: 'blur', max: 120, message: t('validation.max.string', { max: 120 }) }],
        is_super: [{ type: 'enum', trigger: 'change', enum: (tm('common.status.whether') as { value: any; label: string }[]).map((item) => item.value), message: t('validation.select') }],
        password: [
            { required: computed((): boolean => (saveForm.data.id ? false : true)), message: t('validation.required') },
            { type: 'string', trigger: 'blur', min: 6, max: 20, message: t('validation.between.string', { min: 6, max: 20 }) },
        ],
        id_card_no: [{ type: 'string', trigger: 'blur', max: 30, message: t('validation.max.string', { max: 30 }) }],
        id_card_name: [{ type: 'string', trigger: 'blur', max: 30, message: t('validation.max.string', { max: 30 }) }],
        id_card_gender: [{ type: 'enum', trigger: 'change', enum: (tm('admin.admin.status.id_card_gender') as { value: any; label: string }[]).map((item) => item.value), message: t('validation.select') }],
        id_card_birthday: [{ type: 'string', trigger: 'change', message: t('validation.select') }],
        id_card_address: [{ type: 'string', trigger: 'blur', max: 120, message: t('validation.max.string', { max: 120 }) }],
        role_id_arr: [
            { type: 'array', trigger: 'change', message: t('validation.select'), defaultField: { type: 'integer', min: 1, max: 4294967295, message: t('validation.select') } }, // 限制数组数量时用：max: 10, message: t('validation.max.select', { max: 10 })
        ],
        is_stop: [{ type: 'enum', trigger: 'change', enum: (tm('common.status.whether') as { value: any; label: string }[]).map((item) => item.value), message: t('validation.select') }],
    } as { [propName: string]: { [propName: string]: any } | { [propName: string]: any }[] },
    submit: () => {
        saveForm.ref.validate(async (valid: boolean) => {
            if (!valid) {
                return
            }
            saveForm.loading = true
            const param = removeEmptyOfObj(saveForm.data)
            param.scene_id === undefined && (param.scene_id = '')
            param.rel_id === undefined && (param.rel_id = 0)
            param.birthday === undefined && (param.birthday = '')
            param.password ? (param.password = md5(param.password)) : delete param.password
            param.id_card_birthday === undefined && (param.id_card_birthday = '')
            try {
                if (param.id) {
                    param.filter = { id: param.id }
                    await request(t('config.VITE_HTTP_API_PREFIX') + '/admin/admin/update', param, true)
                } else {
                    await request(t('config.VITE_HTTP_API_PREFIX') + '/admin/admin/create', param, true)
                }
                listCommon.ref.getList(true)
                saveCommon.visible = false
            } finally {
                saveForm.loading = false
            }
        })
    },
})

const saveDrawer = reactive({
    ref: null as any,
    size: useSettingStore().saveDrawer.size,
    beforeClose: (done: Function) => {
        if (useSettingStore().saveDrawer.isTipClose) {
            ElMessageBox.confirm('', {
                type: 'info',
                title: t('common.tip.configExit'),
                center: true,
                showClose: false,
            }).then(() => done())
        } else {
            done()
        }
    },
    buttonClose: () => saveDrawer.ref.handleClose(), //saveCommon.visible = false //不会触发beforeClose
})
</script>

<template>
    <el-drawer class="save-drawer" :ref="(el: any) => saveDrawer.ref = el" v-model="saveCommon.visible" :title="saveCommon.title" :size="saveDrawer.size" :before-close="saveDrawer.beforeClose">
        <el-scrollbar>
            <el-form :ref="(el: any) => saveForm.ref = el" :model="saveForm.data" :rules="saveForm.rules" label-width="auto" :status-icon="true" :scroll-to-error="true">
                <!-- <el-form-item :label="t('admin.admin.name.scene_id')" prop="scene_id">
                    <my-select v-model="saveForm.data.scene_id" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/auth/scene/list' }" />
                </el-form-item> -->
                <!-- <el-form-item :label="t('admin.admin.name.rel_id')" prop="rel_id"> -->
                <!-- 可选择组件<my-select>或<my-cascader>使用，但需手动确认关联表，并修改接口路径 -->
                <!-- <el-input-number v-model="saveForm.data.rel_id" :placeholder="t('admin.admin.name.rel_id')" :min="0" :max="4294967295" :precision="0" :controls="false" :value-on-clear="0" /> -->
                <!-- <my-select v-model="saveForm.data.rel_id" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/admin/rel/list' }" /> -->
                <!-- <my-cascader v-model="saveForm.data.rel_id" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/admin/rel/tree' }" :props="{ emitPath: false }" /> -->
                <!-- </el-form-item> -->
                <!-- <el-form-item :label="t('admin.admin.name.admin_type')" prop="admin_type">
                    <el-radio-group v-model="saveForm.data.admin_type">
                        <el-radio v-for="(item, index) in (tm('admin.admin.status.admin_type') as any)" :key="index" :value="item.value">
                            {{ item.label }}
                        </el-radio>
                    </el-radio-group>
                </el-form-item> -->
                <el-form-item :label="t('admin.admin.name.account')" prop="account">
                    <el-input v-model="saveForm.data.account" :placeholder="t('admin.admin.name.account')" maxlength="20" :show-word-limit="true" :clearable="true" style="max-width: 250px">
                        <template v-if="loginNamePrefix" #prepend>{{ loginNamePrefix }}</template>
                    </el-input>
                    <el-alert :title="t('common.tip.notDuplicate') + (loginNamePrefix ? t('admin.admin.tip.login_name_prefix', { login_name_prefix: loginNamePrefix }) : '')" type="info" :show-icon="true" :closable="false" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.phone')" prop="phone">
                    <el-input v-model="saveForm.data.phone" :placeholder="t('admin.admin.name.phone')" maxlength="20" :show-word-limit="true" :clearable="true" style="max-width: 250px">
                        <template v-if="loginNamePrefix" #prepend>{{ loginNamePrefix }}</template>
                    </el-input>
                    <el-alert :title="t('common.tip.notDuplicate') + (loginNamePrefix ? t('admin.admin.tip.login_name_prefix', { login_name_prefix: loginNamePrefix }) : '')" type="info" :show-icon="true" :closable="false" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.email')" prop="email">
                    <el-input v-model="saveForm.data.email" :placeholder="t('admin.admin.name.email')" maxlength="60" :show-word-limit="true" :clearable="true" style="max-width: 250px">
                        <template v-if="loginNamePrefix" #prepend>{{ loginNamePrefix }}</template>
                    </el-input>
                    <el-alert :title="t('common.tip.notDuplicate') + (loginNamePrefix ? t('admin.admin.tip.login_name_prefix', { login_name_prefix: loginNamePrefix }) : '')" type="info" :show-icon="true" :closable="false" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.password')" prop="password">
                    <el-input v-model="saveForm.data.password" :placeholder="t('admin.admin.name.password')" minlength="6" maxlength="20" :show-word-limit="true" :clearable="true" :show-password="true" style="max-width: 250px" />
                    <el-alert v-if="saveForm.data.id" :title="t('common.tip.notRequired')" type="info" :show-icon="true" :closable="false" />
                </el-form-item>
                <!-- <el-form-item :label="t('admin.admin.name.auth_type')" prop="auth_type">
                    <el-radio-group v-model="saveForm.data.auth_type">
                        <el-radio v-for="(item, index) in (tm('admin.admin.status.auth_type') as any)" :key="index" :value="item.value">
                            {{ item.label }}
                        </el-radio>
                    </el-radio-group>
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.openid')" prop="openid">
                    <el-input v-model="saveForm.data.openid" :placeholder="t('admin.admin.name.openid')" maxlength="60" :show-word-limit="true" :clearable="true" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.unionid')" prop="unionid">
                    <el-input v-model="saveForm.data.unionid" :placeholder="t('admin.admin.name.unionid')" maxlength="60" :show-word-limit="true" :clearable="true" />
                </el-form-item> -->
                <el-form-item :label="t('admin.admin.name.nickname')" prop="nickname">
                    <el-input v-model="saveForm.data.nickname" :placeholder="t('admin.admin.name.nickname')" maxlength="30" :show-word-limit="true" :clearable="true" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.avatar')" prop="avatar">
                    <my-upload v-model="saveForm.data.avatar" accept="image/*" size="small" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.gender')" prop="gender">
                    <el-radio-group v-model="saveForm.data.gender">
                        <el-radio v-for="(item, index) in (tm('admin.admin.status.gender') as any)" :key="index" :value="item.value">
                            {{ item.label }}
                        </el-radio>
                    </el-radio-group>
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.birthday')" prop="birthday">
                    <el-date-picker v-model="saveForm.data.birthday" type="date" :placeholder="t('admin.admin.name.birthday')" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 160px" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.address')" prop="address">
                    <el-input v-model="saveForm.data.address" :placeholder="t('admin.admin.name.address')" maxlength="120" :show-word-limit="true" :clearable="true" />
                </el-form-item>
                <!-- <el-form-item :label="t('admin.admin.name.is_super')" prop="is_super">
                    <el-switch
                        v-model="saveForm.data.is_super"
                        :active-value="(tm('common.status.whether') as any[])[1].value"
                        :inactive-value="(tm('common.status.whether') as any[])[0].value"
                        :active-text="(tm('common.status.whether') as any[])[1].label"
                        :inactive-text="(tm('common.status.whether') as any[])[0].label"
                        :inline-prompt="true"
                        style="--el-switch-on-color: var(--el-color-danger); --el-switch-off-color: var(--el-color-success)"
                    />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.password')" prop="password">
                    <el-input v-model="saveForm.data.password" :placeholder="t('admin.admin.name.password')" minlength="6" maxlength="20" :show-word-limit="true" :clearable="true" :show-password="true" style="max-width: 250px" />
                    <el-alert v-if="saveForm.data.id" :title="t('common.tip.notRequired')" type="info" :show-icon="true" :closable="false" />
                </el-form-item> -->
                <el-form-item :label="t('admin.admin.name.id_card_no')" prop="id_card_no">
                    <el-input v-model="saveForm.data.id_card_no" :placeholder="t('admin.admin.name.id_card_no')" maxlength="30" :show-word-limit="true" :clearable="true" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.id_card_name')" prop="id_card_name">
                    <el-input v-model="saveForm.data.id_card_name" :placeholder="t('admin.admin.name.id_card_name')" maxlength="30" :show-word-limit="true" :clearable="true" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.id_card_gender')" prop="id_card_gender">
                    <el-radio-group v-model="saveForm.data.id_card_gender">
                        <el-radio v-for="(item, index) in (tm('admin.admin.status.id_card_gender') as any)" :key="index" :value="item.value">
                            {{ item.label }}
                        </el-radio>
                    </el-radio-group>
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.id_card_birthday')" prop="id_card_birthday">
                    <el-date-picker v-model="saveForm.data.id_card_birthday" type="date" :placeholder="t('admin.admin.name.id_card_birthday')" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 160px" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.id_card_address')" prop="id_card_address">
                    <el-input v-model="saveForm.data.id_card_address" :placeholder="t('admin.admin.name.id_card_address')" maxlength="120" :show-word-limit="true" :clearable="true" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.role_id_arr')" prop="role_id_arr">
                    <!-- 建议：大表用<my-select>（滚动分页），小表用<my-transfer>（无分页） -->
                    <!-- <my-select v-model="saveForm.data.role_id_arr" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/auth/role/list' }" :multiple="true" :collapse-tags="true" :collapse-tags-tooltip="true" /> -->
                    <my-transfer v-model="saveForm.data.role_id_arr" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/auth/role/list' }" />
                </el-form-item>
                <el-form-item :label="t('admin.admin.name.is_stop')" prop="is_stop">
                    <el-switch
                        v-model="saveForm.data.is_stop"
                        :active-value="(tm('common.status.whether') as any[])[1].value"
                        :inactive-value="(tm('common.status.whether') as any[])[0].value"
                        :active-text="(tm('common.status.whether') as any[])[1].label"
                        :inactive-text="(tm('common.status.whether') as any[])[0].label"
                        :inline-prompt="true"
                        style="--el-switch-on-color: var(--el-color-danger); --el-switch-off-color: var(--el-color-success)"
                    />
                </el-form-item>
            </el-form>
        </el-scrollbar>
        <template #footer>
            <el-button @click="saveDrawer.buttonClose">{{ t('common.cancel') }}</el-button>
            <el-button type="primary" @click="saveForm.submit" :loading="saveForm.loading">{{ t('common.save') }}</el-button>
        </template>
    </el-drawer>
</template>
