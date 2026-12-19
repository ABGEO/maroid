<script lang="ts">
	import type { Snippet } from 'svelte';
	import { onDestroy } from 'svelte';

	import {
		Content,
		Form,
		createForm,
		getValueSnapshot,
		setFormContext,
		setValue,
		updateErrors,
		type Schema,
		type UiSchemaRoot,
		type ValidationError
	} from '@sjsf/form';

	import { createFormValidator } from '@sjsf/cfworker-validator';
	import { theme } from '@sjsf/daisyui5-theme';
	import { createFormIdBuilder } from '@sjsf/form/id-builders/modern';
	import { createFormMerger } from '@sjsf/form/mergers/modern';
	import { resolver } from '@sjsf/form/resolvers/basic';
	import { translation } from '@sjsf/form/translations/en';

	import type { FieldFailure, SettingsValues } from '#lib/api/index.ts';
	import { pathOf } from '#lib/settings/pointer.ts';

	interface Props {
		schema: Schema;
		uiSchema: UiSchemaRoot;
		initialValue: SettingsValues;
		onsubmit: (value: SettingsValues) => void;
		footer: Snippet;
		disabled?: boolean;
	}

	let { schema, uiSchema, initialValue, onsubmit, footer, disabled = false }: Props = $props();

	// The parent remounts this component when the loaded settings change, so the form
	// captures them once and never reads them again.
	// svelte-ignore state_referenced_locally
	const form = createForm<SettingsValues>({
		theme,
		schema,
		uiSchema,
		initialValue,
		resolver,
		translation,
		merger: createFormMerger,
		validator: createFormValidator,
		idBuilder: createFormIdBuilder,
		disabled,
		onSubmit: (value) => onsubmit(value)
	});

	setFormContext(form);

	const initial = JSON.stringify(getValueSnapshot(form));

	/** Answers whether the values differ from the values that the form opened with. */
	export function changed(): boolean {
		return JSON.stringify(getValueSnapshot(form)) !== initial;
	}

	/** Answers the values that the form shows. */
	export function current(): SettingsValues {
		return getValueSnapshot(form) as SettingsValues;
	}

	/** Puts the values in the form. */
	export function fill(value: SettingsValues): void {
		setValue(form, value);
	}

	onDestroy(() => {
		form.submission.abort();
		form.fieldsValidation.abort();
	});

	/** Puts the field messages of a rejected save on their own fields. */
	export function showFieldErrors(failures: FieldFailure[]): void {
		const errors: ValidationError[] = failures.map((failure) => ({
			path: pathOf(failure.pointer),
			message: failure.detail
		}));

		updateErrors(form, errors);
	}
</script>

<Form>
	<Content />
	{@render footer()}
</Form>
