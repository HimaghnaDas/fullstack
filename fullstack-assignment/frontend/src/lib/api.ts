const API_BASE_URL = 'http://localhost:8080/api';

export interface Guest {
    id: number;
    name: string;
    email: string;
    phone: string;
    status: 'pending' | 'attending' | 'declined';
    created_at: string;
}

export interface CreateGuestData {
    name: string;
    email: string;
    phone: string;
    status?: 'pending' | 'attending' | 'declined';
}

// FIXED BUG #3: Changed 'filter' to 'status' to match backend expectation
export async function getGuests(statusFilter?: string): Promise<Guest[]> {
    let url = `${API_BASE_URL}/guests`;
    
    if (statusFilter) {
        url += `?status=${statusFilter}`;  // FIXED: was '?filter=${statusFilter}'
    }

    const response = await fetch(url);
    
    if (!response.ok) {
        throw new Error('Failed to fetch guests');
    }

    return response.json();
}

export async function getGuest(id: number): Promise<Guest> {
    const response = await fetch(`${API_BASE_URL}/guests/${id}`);
    
    if (!response.ok) {
        throw new Error('Failed to fetch guest');
    }

    return response.json();
}

export async function createGuest(data: CreateGuestData): Promise<Guest> {
    const response = await fetch(`${API_BASE_URL}/guests`, {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(data)
    });

    if (!response.ok) {
        const error = await response.json();
        throw new Error(error.error || 'Failed to create guest');
    }

    return response.json();
}

export async function deleteGuest(id: number): Promise<void> {
    const response = await fetch(`${API_BASE_URL}/guests/${id}`, {
        method: 'DELETE'
    });

    if (!response.ok) {
        throw new Error('Failed to delete guest');
    }
}

export async function updateGuest(id: number, data: Partial<CreateGuestData>): Promise<Guest> {
    const response = await fetch(`${API_BASE_URL}/guests/${id}`, {
        method: 'PUT',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(data)
    });

    if (!response.ok) {
        const error = await response.json();
        throw new Error(error.error || 'Failed to update guest');
    }

    return response.json();
}

// Get event details (for RSVP page)
export interface EventDetails {
    title: string;
    date: string;
    time: string;
    location: string;
    description: string;
}

export async function getEventDetails(): Promise<EventDetails> {
    const response = await fetch(`${API_BASE_URL}/event`);
    
    if (!response.ok) {
        throw new Error('Failed to fetch event details');
    }

    return response.json();
}
