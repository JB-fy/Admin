<script setup lang="tsx">
import dayjs from 'dayjs'

const { t, tm } = useI18n()

const queryCommon = inject('queryCommon') as { data: { [propName: string]: any } }
queryCommon.data = {
    ...queryCommon.data,
    time_range: undefined, //[new Date().setHours(0, 0, 0), new Date().setHours(23, 59, 59)]
    time_range_start: computed(() => (queryCommon.data.time_range?.length ? dayjs(queryCommon.data.time_range[0]).format('YYYY-MM-DD HH:mm:ss') : undefined)),
    time_range_end: computed(() => (queryCommon.data.time_range?.length ? dayjs(queryCommon.data.time_range[1]).format('YYYY-MM-DD HH:mm:ss') : undefined)),
}
const listCommon = inject('listCommon') as { ref: any }
const queryForm = reactive({
    ref: null as any,
    loading: false,
    submit: () => {
        queryForm.loading = true
        listCommon.ref.getList(true).finally(() => (queryForm.loading = false))
    },
    reset: () => queryForm.ref.resetFields(),
})
</script>

<template>
    <el-form class="query-form" :ref="(el: any) => queryForm.ref = el" :model="queryCommon.data" :inline="true" @keyup.enter="queryForm.submit">
        <el-form-item prop="id">
            <el-input-number v-model="queryCommon.data.id" :placeholder="t('common.name.id')" :min="1" :max="4294967295" :precision="0" :controls="false" />
        </el-form-item>
        <el-form-item prop="label">
            <el-input v-model="queryCommon.data.label" :placeholder="t('common.name.label')" maxlength="30" :clearable="true" />
        </el-form-item>
        <el-form-item prop="scene_id">
            <my-select
                v-model="queryCommon.data.scene_id"
                :placeholder="t('admin.admin.name.scene_id')"
                :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/auth/scene/list' }"
                @change="() => ((queryCommon.data.rel_id = undefined), (queryCommon.data.role_id = undefined))"
            />
        </el-form-item>
        <el-form-item prop="rel_id">
            <!-- 可选择组件<my-select>或<my-cascader>使用，但需手动确认关联表，并修改接口路径 -->
            <!-- <el-input-number v-model="queryCommon.data.rel_id" :placeholder="t('admin.admin.name.rel_id')" :min="0" :max="4294967295" :precision="0" :controls="false" /> -->
            <!-- <my-select v-model="queryCommon.data.rel_id" :placeholder="t('admin.admin.name.rel_id')" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/admin/rel/list' }" /> -->
            <!-- <my-cascader v-model="queryCommon.data.rel_id" :placeholder="t('admin.admin.name.rel_id')" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/admin/rel/tree' }" :props="{ emitPath: false }" /> -->
            <my-select v-model="queryCommon.data.rel_id" :placeholder="t('admin.admin.name.rel_id')" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/org/org/list' }" :disabled="![`org`].includes(queryCommon.data.scene_id)" />
        </el-form-item>
        <el-form-item prop="admin_type">
            <el-select-v2 v-model="queryCommon.data.admin_type" :options="tm('admin.admin.status.admin_type')" :placeholder="t('admin.admin.name.admin_type')" :clearable="true" style="width: 86px" />
        </el-form-item>
        <el-form-item prop="account">
            <el-input v-model="queryCommon.data.account" :placeholder="t('admin.admin.name.account')" maxlength="20" :clearable="true" />
        </el-form-item>
        <el-form-item prop="phone">
            <el-input v-model="queryCommon.data.phone" :placeholder="t('admin.admin.name.phone')" maxlength="20" :clearable="true" />
        </el-form-item>
        <el-form-item prop="email">
            <el-input v-model="queryCommon.data.email" :placeholder="t('admin.admin.name.email')" maxlength="60" :clearable="true" />
        </el-form-item>
        <el-form-item prop="auth_type">
            <el-select-v2 v-model="queryCommon.data.auth_type" :options="tm('admin.admin.status.auth_type')" :placeholder="t('admin.admin.name.auth_type')" :clearable="true" style="width: 114px" />
        </el-form-item>
        <el-form-item prop="nickname">
            <el-input v-model="queryCommon.data.nickname" :placeholder="t('admin.admin.name.nickname')" maxlength="30" :clearable="true" />
        </el-form-item>
        <el-form-item prop="gender">
            <el-select-v2 v-model="queryCommon.data.gender" :options="tm('admin.admin.status.gender')" :placeholder="t('admin.admin.name.gender')" :clearable="true" style="width: 100px" />
        </el-form-item>
        <el-form-item prop="birthday">
            <el-date-picker v-model="queryCommon.data.birthday" type="date" :placeholder="t('admin.admin.name.birthday')" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 160px" />
        </el-form-item>
        <el-form-item prop="is_super">
            <el-select-v2 v-model="queryCommon.data.is_super" :options="tm('common.status.whether')" :placeholder="t('admin.admin.name.is_super')" :clearable="true" style="width: 86px" />
        </el-form-item>
        <el-form-item prop="id_card_no">
            <el-input v-model="queryCommon.data.id_card_no" :placeholder="t('admin.admin.name.id_card_no')" maxlength="30" :clearable="true" />
        </el-form-item>
        <el-form-item prop="id_card_name">
            <el-input v-model="queryCommon.data.id_card_name" :placeholder="t('admin.admin.name.id_card_name')" maxlength="30" :clearable="true" />
        </el-form-item>
        <el-form-item prop="id_card_gender">
            <el-select-v2 v-model="queryCommon.data.id_card_gender" :options="tm('admin.admin.status.id_card_gender')" :placeholder="t('admin.admin.name.id_card_gender')" :clearable="true" style="width: 128px" />
        </el-form-item>
        <el-form-item prop="id_card_birthday">
            <el-date-picker v-model="queryCommon.data.id_card_birthday" type="date" :placeholder="t('admin.admin.name.id_card_birthday')" format="YYYY-MM-DD" value-format="YYYY-MM-DD" style="width: 160px" />
        </el-form-item>
        <el-form-item prop="role_id">
            <my-select v-model="queryCommon.data.role_id" :placeholder="t('admin.admin.name.role_id_arr')" :api="{ code: t('config.VITE_HTTP_API_PREFIX') + '/auth/role/list', param: { filter: { rel_id: 0, scene_id: queryCommon.data.scene_id } } }" />
        </el-form-item>
        <el-form-item prop="is_stop">
            <el-select-v2 v-model="queryCommon.data.is_stop" :options="tm('common.status.whether')" :placeholder="t('admin.admin.name.is_stop')" :clearable="true" style="width: 86px" />
        </el-form-item>
        <el-form-item prop="time_range">
            <el-date-picker
                v-model="queryCommon.data.time_range"
                type="datetimerange"
                range-separator="-"
                :default-time="[new Date(2000, 0, 1, 0, 0, 0), new Date(2000, 0, 1, 23, 59, 59)]"
                :start-placeholder="t('common.name.timeRangeStart')"
                :end-placeholder="t('common.name.timeRangeEnd')"
            />
        </el-form-item>
        <el-form-item>
            <el-button type="primary" @click="queryForm.submit" :loading="queryForm.loading"><autoicon-ep-search />{{ t('common.query') }}</el-button>
            <el-button type="info" @click="queryForm.reset"><autoicon-ep-circle-close />{{ t('common.reset') }}</el-button>
        </el-form-item>
    </el-form>
</template>
