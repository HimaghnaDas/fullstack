<script lang="ts">
	import { onMount } from 'svelte';
	import { createGuest, getEventDetails, type EventDetails, type CreateGuestData } from '$lib/api';
	import GuestModal from '$lib/components/GuestModal.svelte';

	let eventDetails = $state<EventDetails | null>(null);
	let showModal = $state(false);
	let loadingEvent = $state(true);
	let eventError = $state<string | null>(null);
	let formSubmitting = $state(false);
	let formError = $state<string | null>(null);
	let successMessage = $state<string | null>(null);

	async function loadEventDetails() {
		try {
			loadingEvent = true;
			eventError = null;
			eventDetails = await getEventDetails();
		} catch (e) {
			eventError = e instanceof Error ? e.message : 'Failed to load event details';
			// Fallback event details
			eventDetails = {
				title: 'Our Upcoming Event',
				date: '2025-11-15',
				time: '18:00',
				location: 'Grand Ballroom, Downtown Convention Center',
				description: 'Join us for an amazing evening of celebration, networking, and unforgettable memories!'
			};
		} finally {
			loadingEvent = false;
		}
	}

	async function handleSubmit(data: CreateGuestData) {
		try {
			formSubmitting = true;
			formError = null;
			successMessage = null;

			await createGuest(data);

			showModal = false;
			successMessage = `Thank you ${data.name}! Your RSVP has been received. We'll see you at the event!`;
			
			// Clear success message after 5 seconds
			setTimeout(() => {
				successMessage = null;
			}, 5000);
		} catch (e) {
			formError = e instanceof Error ? e.message : 'Failed to submit RSVP';
		} finally {
			formSubmitting = false;
		}
	}

	function handleModalClose() {
		showModal = false;
		formError = null;
	}

	onMount(() => {
		loadEventDetails();
	});
</script>

<div class="min-h-screen bg-gradient-to-br from-blue-50 to-indigo-100 py-12">
	<div class="max-w-2xl mx-auto px-4">
		<!-- Hero Section -->
		<div class="text-center mb-12">
			<h1 class="text-5xl font-bold text-gray-900 mb-4">You're Invited!</h1>
			<p class="text-xl text-gray-600">Please join us for an unforgettable celebration</p>
		</div>

		{#if loadingEvent}
			<div class="bg-white rounded-lg shadow-lg p-8 text-center">
				<p class="text-gray-500">Loading event details...</p>
			</div>
		{:else if eventDetails}
			<!-- Event Info Card -->
			<div class="bg-white rounded-lg shadow-lg p-8 mb-8">
				<div class="mb-8 pb-8 border-b border-gray-200">
					<h2 class="text-3xl font-bold text-gray-900 mb-6">{eventDetails.title}</h2>

					<div class="space-y-4">
						<!-- Date and Time -->
						<div class="flex items-start gap-4">
							<div class="flex-shrink-0">
								<svg
									class="w-6 h-6 text-blue-600"
									fill="none"
									stroke="currentColor"
									viewBox="0 0 24 24"
								>
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										stroke-width="2"
										d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
									/>
								</svg>
							</div>
							<div>
								<p class="text-sm font-medium text-gray-600">Date & Time</p>
								<p class="text-lg font-semibold text-gray-900">
									{new Date(eventDetails.date).toLocaleDateString('en-US', {
										weekday: 'long',
										month: 'long',
										day: 'numeric',
										year: 'numeric'
									})}
									at {eventDetails.time}
								</p>
							</div>
						</div>

						<!-- Location -->
						<div class="flex items-start gap-4">
							<div class="flex-shrink-0">
								<svg
									class="w-6 h-6 text-blue-600"
									fill="none"
									stroke="currentColor"
									viewBox="0 0 24 24"
								>
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										stroke-width="2"
										d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z"
									/>
									<path
										stroke-linecap="round"
										stroke-linejoin="round"
										stroke-width="2"
										d="M15 11a3 3 0 11-6 0 3 3 0 016 0z"
									/>
								</svg>
							</div>
							<div>
								<p class="text-sm font-medium text-gray-600">Location</p>
								<p class="text-lg font-semibold text-gray-900">{eventDetails.location}</p>
							</div>
						</div>

						<!-- Description -->
						<div class="bg-blue-50 rounded-lg p-4 mt-6">
							<p class="text-gray-700">{eventDetails.description}</p>
						</div>
					</div>
				</div>

				<!-- RSVP Section -->
				<div>
					<h3 class="text-2xl font-bold text-gray-900 mb-6">Please RSVP</h3>

					{#if successMessage}
						<div
							class="bg-green-50 border border-green-200 text-green-800 px-6 py-4 rounded-lg mb-6 flex items-start gap-3"
						>
							<svg
								class="w-5 h-5 text-green-600 flex-shrink-0 mt-0.5"
								fill="currentColor"
								viewBox="0 0 20 20"
							>
								<path
									fill-rule="evenodd"
									d="M10 18a8 8 0 100-16 8 8 0 000 16zm3.707-9.293a1 1 0 00-1.414-1.414L9 10.586 7.707 9.293a1 1 0 00-1.414 1.414l2 2a1 1 0 001.414 0l4-4z"
									clip-rule="evenodd"
								/>
							</svg>
							<span>{successMessage}</span>
						</div>
					{/if}

					<button
						onclick={() => (showModal = true)}
						class="w-full bg-gradient-to-r from-blue-600 to-indigo-600 hover:from-blue-700 hover:to-indigo-700 text-white px-8 py-4 rounded-lg font-semibold text-lg transition-all transform hover:scale-105 active:scale-95"
					>
						Let's RSVP Now
					</button>

					<p class="text-center text-gray-600 text-sm mt-4">
						We can't wait to see you there! Fill out the form to confirm your attendance.
					</p>
				</div>
			</div>
		{/if}
	</div>

	<!-- RSVP Modal -->
	<GuestModal
		isOpen={showModal}
		title="Confirm Your RSVP"
		isSubmitting={formSubmitting}
		error={formError}
		onsubmit={handleSubmit}
		onclose={handleModalClose}
	/>
</div>

<style>
	:global(body) {
		overflow-y: auto;
	}
</style>
