<script setup lang="ts">
import { Form, Head } from '@inertiajs/vue3';
import { Button, PasswordInput, Stack } from '@mantine-vue/core';
import { store } from '@/routes/password/confirm';

defineOptions({
    layout: {
        title: 'Confirm password',
        description:
            'This is a secure area of the application. Please confirm your password before continuing.',
    },
});
</script>

<template>
    <Head title="Confirm password" />

    <Stack gap="lg">
        <Form
            v-bind="store.form()"
            reset-on-success
            v-slot="{ errors, processing }"
        >
            <Stack gap="md">
                <PasswordInput
                    id="password"
                    name="password"
                    label="Password"
                    autocomplete="current-password"
                    required
                    autofocus
                    :error="errors.password"
                />
                <Button
                    type="submit"
                    fullWidth
                    :loading="processing"
                    data-test="confirm-password-button"
                >
                    Confirm password
                </Button>
            </Stack>
        </Form>
    </Stack>
</template>
