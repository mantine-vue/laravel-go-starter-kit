<script setup lang="ts">
import { Head } from '@inertiajs/vue3';
import { Button, Center, Divider, Group, Stack, Text } from '@mantine-vue/core';
import { Link } from '@/lib/link';
import { home } from '@/routes';

defineProps<{
    error: {
        status: number;
        message: string;
    };
}>();
</script>

<template>
    <Head :title="error.message" />

    <Center mih="100dvh" p="md">
        <Stack align="center" gap="lg">
            <Group gap="md" wrap="nowrap">
                <Text fz="lg" fw="600">{{ error.status }}</Text>
                <Divider orientation="vertical" />
                <Text size="sm" c="dimmed">{{ error.message }}</Text>
            </Group>
            <Button
                :component="Link"
                :href="home()"
                variant="default"
                size="xs"
            >
                Go home
            </Button>
        </Stack>
    </Center>
</template>
