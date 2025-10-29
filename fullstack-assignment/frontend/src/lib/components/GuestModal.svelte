<script lang="ts">
	import type { Guest, CreateGuestData } from '$lib/api';

	interface Props {
		isOpen?: boolean;
		title?: string;
		guest?: Guest | null;
		isSubmitting?: boolean;
		error?: string | null;
		onsubmit?: (data: CreateGuestData) => void;
		onclose?: () => void;
	}

	let {
		isOpen = false,
		title = 'Add Guest',
		guest = null,
		isSubmitting = false,
		error = null,
		onsubmit,
		onclose
	}: Props = $props();

	let formName = $state(guest?.name || '');
	let formEmail = $state(guest?.email || '');
	let formPhone = $state(guest?.phone || '');
	let formStatus = $state<'pending' | 'attending' | 'declined'>(
		guest?.status || 'pending'
	);
	let localError = $state<string | null>(error);

	function validateEmail(email: string): boolean {
		const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;
		return emailRegex.test(email.trim());
	}

	function handleSubmit(e: Event) {
		e.preventDefault();

		// Reset error
		localError = null;

		// Validation
		if (!formName.trim()) {
			localError = 'Name is required';
			return;
		}

		if (!formEmail.trim()) {
			localError = 'Email is required';
			return;
		}

		// FIXED BUG #2: Add email format validation
		if (!validateEmail(formEmail)) {
			localError = 'Please enter a valid email address';
			return;
		}

		if (formPhone.trim() && formPhone.trim().length < 10) {
			localError = 'Phone number must be at least 10 digits';
			return;
		}

		if (onsubmit) {
			onsubmit({
				name: formName,
				email: formEmail,
				phone: formPhone,
				status: formStatus
			});
		}
	}

	function handleClose() {
		if (!isSubmitting) {
			formName = '';
			formEmail = '';
			formPhone = '';
			formStatus = 'pending';
			localError = null;
			if (onclose) {
				onclose();
			}
		}
	}

	function handleBackdropClick(e: MouseEvent) {
		if (e.target === e.currentTarget) {
			handleClose();
		}
	}

	// Update localError when prop changes
	$effect(() => {
		localError = error;
	});
</script>

{#if isOpen}
	<div
		class="fixed inset-0 bg-black bg-opacity-50 z-40 flex items-center justify-center p-4"
		onclick={handleBackdropClick}
		role="dialog"
		aria-modal="true"
	>
		<div
			class="bg-white rounded-lg shadow-lg max-w-md w-full max-h-[90vh] overflow-y-auto"
			onclick={(e) => e.stopPropagation()}
		>
			<!-- Modal Header -->
			<div class="flex items-center justify-between p-6 border-b border-gray-200">
				<h2 class="text-xl font-semibold text-gray-900">{title}</h2>
				<button
					type="button"
					onclick={handleClose}
					disabled={isSubmitting}
					class="text-gray-400 hover:text-gray-600 disabled:opacity-50 transition-colors"
					aria-label="Close modal"
				>
					<svg
						class="w-6 h-6"
						fill="none"
						stroke="currentColor"
						viewBox="0 0 24 24"
					>
						<path
							stroke-linecap="round"
							stroke-linejoin="round"
							stroke-width="2"
							d="M6 18L18 6M6 6l12 12"
						/>
					</svg>
				</button>
			</div>

			<!-- Modal Body -->
			<form onsubmit={handleSubmit} class="p-6 space-y-4">
				{#if localError}
					<div
						class="bg-red-50 border border-red-200 text-red-700 px-4 py-3 rounded-md text-sm"
					>
						{localError}
					</div>
				{/if}

				<!-- Name Field -->
				<div>
					<label for="name" class="block text-sm font-medium text-gray-700 mb-1">
						Name *
					</label>
					<input
						type="text"
						id="name"
						bind:value={formName}
						disabled={isSubmitting}
						class="w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:bg-gray-100 disabled:cursor-not-allowed"
						required
					/>
				</div>

				<!-- Email Field -->
				<div>
					<label for="email" class="block text-sm font-medium text-gray-700 mb-1">
						Email *
					</label>
					<input
						type="email"
						id="email"
						bind:value={formEmail}
						disabled={isSubmitting}
						class="w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:bg-gray-100 disabled:cursor-not-allowed"
						required
					/>
				</div>

				<!-- Phone Field -->
				<div>
					<label for="phone" class="block text-sm font-medium text-gray-700 mb-1">
						Phone
					</label>
					<input
						type="tel"
						id="phone"
						bind:value={formPhone}
						disabled={isSubmitting}
						class="w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:bg-gray-100 disabled:cursor-not-allowed"
					/>
				</div>

				<!-- Status Field -->
				<div>
					<label for="status" class="block text-sm font-medium text-gray-700 mb-1">
						RSVP Status
					</label>
					<select
						id="status"
						bind:value={formStatus}
						disabled={isSubmitting}
						class="w-full border border-gray-300 rounded-md px-3 py-2 focus:outline-none focus:ring-2 focus:ring-blue-500 disabled:bg-gray-100 disabled:cursor-not-allowed"
					>
						<option value="pending">Maybe</option>
						<option value="attending">Yes, I'll be there!</option>
						<option value="declined">Sorry, can't make it</option>
					</select>
				</div>

				<!-- Modal Footer -->
				<div class="flex gap-3 pt-4 border-t border-gray-200">
					<button
						type="submit"
						disabled={isSubmitting}
						class="flex-1 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-400 text-white px-4 py-2 rounded-md font-medium transition-colors"
					>
						{isSubmitting ? 'Saving...' : 'Save Guest'}
					</button>
					<button
						type="button"
						onclick={handleClose}
						disabled={isSubmitting}
						class="flex-1 bg-gray-200 hover:bg-gray-300 disabled:bg-gray-100 text-gray-700 px-4 py-2 rounded-md font-medium transition-colors"
					>
						Cancel
					</button>
				</div>
			</form>
		</div>
	</div>
{/if}
