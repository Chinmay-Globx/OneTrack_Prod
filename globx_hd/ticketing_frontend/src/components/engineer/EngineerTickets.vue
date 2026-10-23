<template>
  <div class="p-6 bg-white rounded-lg shadow-md max-w-7xl mx-auto mt-8">
    <!-- Header -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
      <div>
        <h1 class="text-2xl font-bold text-blue-800">Engineer Dashboard & Tickets</h1>
        <p class="text-sm text-gray-500 mt-0.5">Manage your assigned workload and review company ticket progress</p>
      </div>
      <button 
        v-if="activeTicketFilter && activeViewTab === 'assigned'" 
        @click="setTicketFilter(null)" 
        class="text-sm text-blue-600 hover:text-blue-800 underline font-medium self-start sm:self-auto"
      >
        Clear Filter (Show All {{ assignedTickets.length }})
      </button>
      <button 
        v-if="(allTicketsStatusFilter || allTicketsSearchQuery) && activeViewTab === 'all'" 
        @click="clearAllTicketsFilters" 
        class="text-sm text-blue-600 hover:text-blue-800 underline font-medium self-start sm:self-auto"
      >
        Clear Filter / Search (Show All {{ allOrgTickets.length }})
      </button>
    </div>

    <!-- Primary View Mode Tabs: My Assigned Tickets (Default) vs All Tickets (View Only) -->
    <div class="border-b border-gray-200 mb-6">
      <div class="flex space-x-8">
        <button
          @click="switchViewTab('assigned')"
          :class="[
            activeViewTab === 'assigned'
              ? 'border-blue-600 text-blue-600 font-semibold'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 font-medium',
            'py-3 px-1 border-b-2 text-sm flex items-center gap-2 transition-colors cursor-pointer'
          ]"
        >
          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
          </svg>
          My Assigned Tickets
          <span :class="activeViewTab === 'assigned' ? 'bg-blue-100 text-blue-700' : 'bg-gray-100 text-gray-600'" class="ml-1.5 px-2 py-0.5 rounded-full text-xs font-semibold">
            {{ assignedTickets.length }}
          </span>
        </button>

        <button
          @click="switchViewTab('all')"
          :class="[
            activeViewTab === 'all'
              ? 'border-blue-600 text-blue-600 font-semibold'
              : 'border-transparent text-gray-500 hover:text-gray-700 hover:border-gray-300 font-medium',
            'py-3 px-1 border-b-2 text-sm flex items-center gap-2 transition-colors cursor-pointer'
          ]"
        >
          <svg xmlns="http://www.w3.org/2000/svg" class="h-4 w-4" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" />
          </svg>
          All Tickets (View Only)
          <span :class="activeViewTab === 'all' ? 'bg-blue-100 text-blue-700' : 'bg-gray-100 text-gray-600'" class="ml-1.5 px-2 py-0.5 rounded-full text-xs font-semibold">
            {{ allOrgTickets.length }}
          </span>
        </button>
      </div>
    </div>

    <div v-if="showSuccess" class="text-green-600 mt-2 text-center font-semibold mb-4">
      {{ successMessage }}
    </div>

    <!-- TAB 1 CONTENT: My Assigned Tickets (Overview + Metrics) -->
    <div v-if="activeViewTab === 'assigned'">
      <!-- Ticket Statistics Row (Row 1) -->
      <div class="mb-8">
        <h2 class="text-lg font-bold text-gray-800 mb-3 flex items-center gap-2">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-blue-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 5v2m0 4v2m0 4v2M5 5a2 2 0 00-2 2v3a2 2 0 110 4v3a2 2 0 002 2h14a2 2 0 002-2v-3a2 2 0 110-4V7a2 2 0 00-2-2H5z" />
          </svg>
          Assigned Ticket Overview
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-5 gap-4">
          <!-- Total Assigned Tickets -->
          <div 
            @click="setTicketFilter(null)" 
            :class="['rounded-lg shadow-sm p-4 cursor-pointer border transition-all', activeTicketFilter === null ? 'bg-blue-50 border-blue-400 ring-2 ring-blue-300' : 'bg-white border-blue-100 hover:shadow hover:border-blue-300']"
          >
            <div class="flex items-center gap-3">
              <span class="p-3 bg-blue-100 rounded-full text-blue-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 5v2m0 4v2m0 4v2M5 5a2 2 0 00-2 2v3a2 2 0 110 4v3a2 2 0 002 2h14a2 2 0 002-2v-3a2 2 0 110-4V7a2 2 0 00-2-2H5z" />
                </svg>
              </span>
              <div>
                <div class="text-2xl font-bold text-blue-800">{{ stats.total_tickets || 0 }}</div>
                <div class="text-xs font-medium text-gray-500 uppercase">Total Tickets</div>
              </div>
            </div>
          </div>

          <!-- Open Tickets -->
          <div 
            @click="setTicketFilter('OPEN')" 
            :class="['rounded-lg shadow-sm p-4 cursor-pointer border transition-all', activeTicketFilter === 'OPEN' ? 'bg-orange-50 border-orange-400 ring-2 ring-orange-300' : 'bg-white border-orange-100 hover:shadow hover:border-orange-300']"
          >
            <div class="flex items-center gap-3">
              <span class="p-3 bg-orange-100 rounded-full text-orange-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </span>
              <div>
                <div class="text-2xl font-bold text-orange-800">{{ stats.open_tickets || 0 }}</div>
                <div class="text-xs font-medium text-gray-500 uppercase">Open Tickets</div>
              </div>
            </div>
          </div>

          <!-- In Progress Tickets -->
          <div 
            @click="setTicketFilter('IN_PROGRESS')" 
            :class="['rounded-lg shadow-sm p-4 cursor-pointer border transition-all', activeTicketFilter === 'IN_PROGRESS' ? 'bg-yellow-50 border-yellow-400 ring-2 ring-yellow-300' : 'bg-white border-yellow-100 hover:shadow hover:border-yellow-300']"
          >
            <div class="flex items-center gap-3">
              <span class="p-3 bg-yellow-100 rounded-full text-yellow-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                </svg>
              </span>
              <div>
                <div class="text-2xl font-bold text-yellow-800">{{ stats.in_progress_tickets || 0 }}</div>
                <div class="text-xs font-medium text-gray-500 uppercase">In Progress</div>
              </div>
            </div>
          </div>

          <!-- Resolved Tickets -->
          <div 
            @click="setTicketFilter('RESOLVED')" 
            :class="['rounded-lg shadow-sm p-4 cursor-pointer border transition-all', activeTicketFilter === 'RESOLVED' ? 'bg-teal-50 border-teal-400 ring-2 ring-teal-300' : 'bg-white border-teal-100 hover:shadow hover:border-teal-300']"
          >
            <div class="flex items-center gap-3">
              <span class="p-3 bg-teal-100 rounded-full text-teal-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
              </span>
              <div>
                <div class="text-2xl font-bold text-teal-800">{{ stats.resolved_tickets || 0 }}</div>
                <div class="text-xs font-medium text-gray-500 uppercase">Resolved</div>
              </div>
            </div>
          </div>

          <!-- Closed Tickets -->
          <div 
            @click="setTicketFilter('CLOSED')" 
            :class="['rounded-lg shadow-sm p-4 cursor-pointer border transition-all', activeTicketFilter === 'CLOSED' ? 'bg-gray-100 border-gray-400 ring-2 ring-gray-300' : 'bg-white border-gray-100 hover:shadow hover:border-gray-300']"
          >
            <div class="flex items-center gap-3">
              <span class="p-3 bg-gray-100 rounded-full text-gray-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                </svg>
              </span>
              <div>
                <div class="text-2xl font-bold text-gray-800">{{ stats.closed_tickets || 0 }}</div>
                <div class="text-xs font-medium text-gray-500 uppercase">Closed</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Task Statistics Row (Row 2) -->
      <div class="mb-8">
        <h2 class="text-lg font-bold text-gray-800 mb-3 flex items-center gap-2">
          <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-indigo-600" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v10a2 2 0 002 2h8a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
          </svg>
          Assigned Task Overview
        </h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
          <!-- Total Tasks Card -->
          <div 
            @click="router.push('/engineer/tasks')"
            class="bg-white rounded-lg shadow-sm border border-blue-100 p-4 cursor-pointer hover:shadow hover:border-blue-300 transition-all"
          >
            <div class="flex items-center justify-between">
              <div>
                <p class="text-xs font-semibold text-gray-500 uppercase tracking-wider">Total Tasks</p>
                <h3 class="text-2xl font-bold text-blue-900 mt-1">{{ stats.total_tasks || 0 }}</h3>
              </div>
              <div class="p-3 bg-blue-100 rounded-full text-blue-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v10a2 2 0 002 2h8a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2" />
                </svg>
              </div>
            </div>
            <p class="text-xs text-gray-500 mt-2">All tasks assigned to you</p>
          </div>

          <!-- In Progress Tasks Card -->
          <div 
            @click="router.push('/engineer/tasks?status=IN_PROGRESS')"
            class="bg-white rounded-lg shadow-sm border border-yellow-100 p-4 cursor-pointer hover:shadow hover:border-yellow-300 transition-all"
          >
            <div class="flex items-center justify-between">
              <div>
                <p class="text-xs font-semibold text-gray-500 uppercase tracking-wider">In Progress / Active</p>
                <h3 class="text-2xl font-bold text-yellow-800 mt-1">{{ stats.in_progress_tasks || 0 }}</h3>
              </div>
              <div class="p-3 bg-yellow-100 rounded-full text-yellow-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 10V3L4 14h7v7l9-11h-7z" />
                </svg>
              </div>
            </div>
            <p class="text-xs text-gray-500 mt-2">Active tasks working on</p>
          </div>

          <!-- Manager Verification Pending Card -->
          <div 
            @click="router.push('/engineer/tasks?status=REVIEW_PENDING')"
            class="bg-white rounded-lg shadow-sm border border-purple-100 p-4 cursor-pointer hover:shadow hover:border-purple-300 transition-all"
          >
            <div class="flex items-center justify-between">
              <div>
                <p class="text-xs font-semibold text-gray-500 uppercase tracking-wider">Manager Verification</p>
                <h3 class="text-2xl font-bold text-purple-800 mt-1">{{ stats.review_pending_tasks || 0 }}</h3>
              </div>
              <div class="p-3 bg-purple-100 rounded-full text-purple-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
                </svg>
              </div>
            </div>
            <p class="text-xs text-gray-500 mt-2">Awaiting Manager Verification</p>
          </div>

          <!-- Completed Card -->
          <div 
            @click="router.push('/engineer/tasks?status=COMPLETED')"
            class="bg-white rounded-lg shadow-sm border border-green-100 p-4 cursor-pointer hover:shadow hover:border-green-300 transition-all"
          >
            <div class="flex items-center justify-between">
              <div>
                <p class="text-xs font-semibold text-gray-500 uppercase tracking-wider">Completed Tasks</p>
                <h3 class="text-2xl font-bold text-green-800 mt-1">{{ stats.completed_tasks || 0 }}</h3>
              </div>
              <div class="p-3 bg-green-100 rounded-full text-green-700">
                <svg xmlns="http://www.w3.org/2000/svg" class="h-6 w-6" fill="none" viewBox="0 0 24 24" stroke="currentColor">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
                </svg>
              </div>
            </div>
            <p class="text-xs text-gray-500 mt-2">Verified & Completed</p>
          </div>
        </div>
      </div>
    </div>

    <!-- TAB 2 CONTENT: All Tickets (View Only Banner + Search & Filter) -->
    <div v-else-if="activeViewTab === 'all'" class="mb-6 space-y-4">
      <!-- Read-Only Information Banner -->
      <div class="p-4 rounded-lg bg-blue-50 border border-blue-200 text-blue-900 flex items-start gap-3">
        <svg xmlns="http://www.w3.org/2000/svg" class="h-5 w-5 text-blue-600 mt-0.5 flex-shrink-0" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 12a3 3 0 11-6 0 3 3 0 016 0z" />
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M2.458 12C3.732 7.943 7.523 5 12 5c4.478 0 8.268 2.943 9.542 7-1.274 4.057-5.064 7-9.542 7-4.477 0-8.268-2.943-9.542-7z" />
        </svg>
        <div class="text-sm">
          <div class="font-semibold text-blue-950">Company-wide Tickets Overview (View Mode)</div>
          <p class="text-blue-700 mt-0.5">
            You are browsing all organization tickets across teams and engineers. Tickets not assigned to you are strictly in view mode.
          </p>
        </div>
      </div>

      <!-- Search & Status Filter Controls -->
      <div class="flex flex-col md:flex-row md:items-center justify-between gap-3 bg-gray-50 p-4 rounded-lg border border-gray-200">
        <!-- Search Input -->
        <div class="relative flex-1 max-w-md">
          <input 
            v-model="allTicketsSearchQuery" 
            type="text" 
            placeholder="Search by Ticket ID, Subject, Client, Account, or Engineer..." 
            class="w-full pl-9 pr-4 py-2 border rounded-md text-sm border-gray-300 focus:outline-none focus:ring-2 focus:ring-blue-500 bg-white" 
          />
          <svg class="h-4 w-4 text-gray-400 absolute left-3 top-3" fill="none" viewBox="0 0 24 24" stroke="currentColor">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
          </svg>
        </div>

        <!-- Quick Status Pills -->
        <div class="flex flex-wrap items-center gap-1.5 text-xs font-medium">
          <span class="text-gray-500 mr-1">Status:</span>
          <button 
            @click="allTicketsStatusFilter = null" 
            :class="[allTicketsStatusFilter === null ? 'bg-blue-600 text-white' : 'bg-white text-gray-700 hover:bg-gray-100 border border-gray-300', 'px-3 py-1.5 rounded-full cursor-pointer transition']"
          >
            All ({{ allOrgTickets.length }})
          </button>
          <button 
            @click="allTicketsStatusFilter = 'OPEN'" 
            :class="[allTicketsStatusFilter === 'OPEN' ? 'bg-orange-600 text-white' : 'bg-white text-orange-700 hover:bg-orange-50 border border-orange-200', 'px-3 py-1.5 rounded-full cursor-pointer transition']"
          >
            Open ({{ countAllOrgByStatus('OPEN') }})
          </button>
          <button 
            @click="allTicketsStatusFilter = 'IN_PROGRESS'" 
            :class="[allTicketsStatusFilter === 'IN_PROGRESS' ? 'bg-yellow-600 text-white' : 'bg-white text-yellow-700 hover:bg-yellow-50 border border-yellow-200', 'px-3 py-1.5 rounded-full cursor-pointer transition']"
          >
            In Progress ({{ countAllOrgByStatus('IN_PROGRESS') }})
          </button>
          <button 
            @click="allTicketsStatusFilter = 'RESOLVED'" 
            :class="[allTicketsStatusFilter === 'RESOLVED' ? 'bg-teal-600 text-white' : 'bg-white text-teal-700 hover:bg-teal-50 border border-teal-200', 'px-3 py-1.5 rounded-full cursor-pointer transition']"
          >
            Resolved ({{ countAllOrgByStatus('RESOLVED') }})
          </button>
          <button 
            @click="allTicketsStatusFilter = 'CLOSED'" 
            :class="[allTicketsStatusFilter === 'CLOSED' ? 'bg-gray-600 text-white' : 'bg-white text-gray-700 hover:bg-gray-100 border border-gray-300', 'px-3 py-1.5 rounded-full cursor-pointer transition']"
          >
            Closed ({{ countAllOrgByStatus('CLOSED') }})
          </button>
        </div>
      </div>
    </div>
    
    <!-- Tickets List -->
    <div class="space-y-4">
      <div v-for="ticket in displayedTickets" :key="ticket.id" 
           class="bg-white border border-blue-100 rounded-lg shadow-sm hover:shadow-md transition-shadow duration-200 cursor-pointer"
           @click="openDetail(ticket)">
        
        <!-- Card Content -->
        <div class="p-4">
          <div class="flex items-start justify-between mb-3">
            <div class="flex-1 min-w-0">
              <h3 class="text-lg font-semibold text-blue-900 truncate">
                {{ ticket.subject || 'No Subject' }}
              </h3>
            </div>
          </div>
          
          <div class="flex flex-wrap items-center justify-between gap-3">
            <!-- Left side: Ticket details in a single line with Assigned Engineer indicator -->
            <div class="flex flex-wrap items-center gap-1.5 text-sm text-blue-900">
              <!-- Ticket ID -->
              <span class="font-mono font-medium">{{ ticket.ticket_id }}</span>
              <span class="text-blue-400">•</span>
              
              <!-- Contact Name -->
              <span>{{ ticket.contact ? `${ticket.contact.first_name} ${ticket.contact.last_name}` : 'Unknown Contact' }}</span>
              <span class="text-blue-400">•</span>
              
              <!-- Account Name -->
              <span>{{ ticket.contact?.account?.account_name || ticket.account?.account_name || 'Unknown Account' }}</span>
              <span class="text-blue-400">•</span>
              
              <!-- Date Raised -->
              <span>{{ formatDate(ticket.created_at) }}</span>

              <!-- Assigned Engineer Badge -->
              <span class="text-blue-400">•</span>
              <span 
                v-if="ticket.engineer" 
                :class="[
                  isAssignedToCurrentUser(ticket) 
                    ? 'bg-green-50 text-green-700 border-green-200' 
                    : 'bg-slate-100 text-slate-700 border-slate-200',
                  'inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border'
                ]"
              >
                {{ isAssignedToCurrentUser(ticket) ? '👤 Assigned to You' : `👤 ${ticket.engineer.first_name} ${ticket.engineer.last_name}` }}
              </span>
              <span 
                v-else 
                class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium bg-amber-50 text-amber-700 border border-amber-200"
              >
                ⚠️ Unassigned
              </span>

              <!-- Read-only tag if viewing another engineer's ticket in All Tickets tab -->
              <span 
                v-if="activeViewTab === 'all' && !isAssignedToCurrentUser(ticket)"
                class="inline-flex items-center px-2 py-0.5 rounded text-[11px] font-medium bg-gray-100 text-gray-500 border border-gray-200"
              >
                🔒 Read-Only
              </span>
            </div>
            
            <!-- Right side: Status and Priority -->
            <div class="flex items-center gap-3">
              <!-- Status Badge -->
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium" 
                    :class="getStatusBadgeClass(ticket.ticket_status)">
                {{ ticket.ticket_status }}
              </span>
              
              <!-- Priority Badge -->
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                    :class="getPriorityBadgeClass(ticket.priority)">
                {{ ticket.priority || 'Medium' }}
              </span>
            </div>
          </div>
        </div>
      </div>
      
      <!-- Empty State -->
      <div v-if="!displayedTickets.length" class="text-center py-12">
        <svg class="mx-auto h-12 w-12 text-blue-400" fill="none" viewBox="0 0 24 24" stroke="currentColor">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
        </svg>
        <h3 class="mt-2 text-sm font-medium text-blue-900">
          {{ activeViewTab === 'assigned' ? 'No tickets assigned' : 'No tickets found' }}
        </h3>
        <p class="mt-1 text-sm text-blue-500">
          {{ activeViewTab === 'assigned' ? 'Tickets assigned to you will appear here.' : 'No company tickets match the current filters.' }}
        </p>
      </div>
    </div>

    <!-- Error Modal -->
    <Modal v-if="error" @close="error = ''">
      <div class="text-red-700 font-semibold">{{ error }}</div>
    </Modal>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { formatDateIST } from '../../utils/date';
import Modal from '../ui/Modal.vue';
import { fetchEngineerTickets, fetchAllTicketsForEngineer, fetchEngineerDashboardStats, fetchEngineerTasks } from '../../api/engineer';
import { useAuthStore } from '../../stores/auth';

const router = useRouter();
const route = useRoute();
const auth = useAuthStore();
const formatDate = formatDateIST;

// Active Primary Tab: 'assigned' (default) vs 'all'
const activeViewTab = ref('assigned');

// Tickets lists
const assignedTickets = ref([]);
const allOrgTickets = ref([]);

// Filter & Search states
const activeTicketFilter = ref(null);
const allTicketsStatusFilter = ref(null);
const allTicketsSearchQuery = ref('');

const error = ref('');
const showSuccess = ref(false);
const successMessage = ref('');

const stats = ref({
  total_tickets: 0,
  open_tickets: 0,
  in_progress_tickets: 0,
  resolved_tickets: 0,
  closed_tickets: 0,
  total_tasks: 0,
  in_progress_tasks: 0,
  review_pending_tasks: 0,
  completed_tasks: 0,
});

// Check if ticket is assigned to the currently logged in user
function isAssignedToCurrentUser(ticket) {
  if (!ticket || !auth.user) return false;
  return Number(ticket.assigned_engineer) === Number(auth.user.id);
}

// Switch between 'assigned' and 'all' tabs
function switchViewTab(tab) {
  activeViewTab.value = tab;
}

// Helper to count tickets by status in all organization tickets
function countAllOrgByStatus(status) {
  return allOrgTickets.value.filter(t => {
    const s = (t.ticket_status || '').toUpperCase();
    if (status === 'IN_PROGRESS') {
      return s === 'IN PROGRESS' || s === 'IN_PROGRESS';
    }
    return s === status;
  }).length;
}

function clearAllTicketsFilters() {
  allTicketsStatusFilter.value = null;
  allTicketsSearchQuery.value = '';
}

// Dynamic displayed tickets based on active tab and filters
const displayedTickets = computed(() => {
  if (activeViewTab.value === 'assigned') {
    // Filter assigned tickets by status badge
    if (!activeTicketFilter.value) return assignedTickets.value;
    return assignedTickets.value.filter(t => {
      const s = (t.ticket_status || '').toUpperCase();
      const filter = activeTicketFilter.value.toUpperCase();
      if (filter === 'IN_PROGRESS') {
        return s === 'IN PROGRESS' || s === 'IN_PROGRESS';
      }
      return s === filter;
    });
  } else {
    // Filter all organization tickets by status filter and search query
    let list = allOrgTickets.value;

    if (allTicketsStatusFilter.value) {
      list = list.filter(t => {
        const s = (t.ticket_status || '').toUpperCase();
        const filter = allTicketsStatusFilter.value.toUpperCase();
        if (filter === 'IN_PROGRESS') {
          return s === 'IN PROGRESS' || s === 'IN_PROGRESS';
        }
        return s === filter;
      });
    }

    if (allTicketsSearchQuery.value.trim()) {
      const q = allTicketsSearchQuery.value.trim().toLowerCase();
      list = list.filter(t => {
        const ticketId = (t.ticket_id || '').toLowerCase();
        const subject = (t.subject || '').toLowerCase();
        const contactName = t.contact ? `${t.contact.first_name || ''} ${t.contact.last_name || ''}`.toLowerCase() : '';
        const accountName = (t.contact?.account?.account_name || t.account?.account_name || '').toLowerCase();
        const engineerName = t.engineer ? `${t.engineer.first_name || ''} ${t.engineer.last_name || ''}`.toLowerCase() : '';
        return ticketId.includes(q) || subject.includes(q) || contactName.includes(q) || accountName.includes(q) || engineerName.includes(q);
      });
    }

    return list;
  }
});

function setTicketFilter(filterType) {
  activeTicketFilter.value = filterType;
}

// Badge styling functions (matching Manager implementation exactly)
function getStatusBadgeClass(status) {
  switch (status) {
    case 'OPEN': return 'bg-blue-100 text-blue-800';
    case 'MEETING LOCKED IN WITH OEM': return 'bg-indigo-100 text-indigo-800';
    case 'PARTS ORDERED': return 'bg-purple-100 text-purple-800';
    case 'IN PROGRESS':
    case 'IN_PROGRESS': return 'bg-yellow-100 text-yellow-800';
    case 'RESOLVED': return 'bg-green-100 text-green-800';
    case 'CLOSED': return 'bg-gray-100 text-gray-800';
    case 'ON HOLD': return 'bg-orange-100 text-orange-800';
    case 'ESCALATED': return 'bg-red-100 text-red-800';
    default: return 'bg-gray-100 text-gray-800';
  }
}

function getPriorityBadgeClass(priority) {
  switch (priority) {
    case 'High': return 'bg-red-100 text-red-800';
    case 'Medium': return 'bg-yellow-100 text-yellow-800';
    case 'Low': return 'bg-green-100 text-green-800';
    default: return 'bg-gray-100 text-gray-800';
  }
}

// Load tickets and stats on component mount
onMounted(async () => {
  // Ensure auth user profile is loaded
  if (!auth.user) {
    auth.loadAuth();
  }

  // 1. Fetch Assigned Tickets
  try {
    const result = await fetchEngineerTickets();
    assignedTickets.value = Array.isArray(result.tickets) ? result.tickets : [];

    if (route.query.status) {
      activeTicketFilter.value = route.query.status.toUpperCase();
    }
  } catch (err) {
    error.value = err.message || 'Failed to fetch tickets.';
  }

  // 2. Fetch All Organization Tickets (for View-Only Tab)
  try {
    const allResult = await fetchAllTicketsForEngineer();
    allOrgTickets.value = Array.isArray(allResult.tickets) ? allResult.tickets : [];
  } catch (err) {
    console.warn('Could not fetch all tickets for engineer:', err);
    allOrgTickets.value = assignedTickets.value;
  }

  // 3. Fetch Dashboard Stats
  try {
    const statsData = await fetchEngineerDashboardStats();
    if (statsData) {
      stats.value = statsData;
    }
  } catch (err) {
    console.error('Failed to load dashboard stats:', err);
  }

  // Fallback count calculation if stats total tickets is 0 but local tickets exist
  if (assignedTickets.value.length > 0 && (!stats.value.total_tickets || Number(stats.value.total_tickets) === 0)) {
    stats.value.total_tickets = assignedTickets.value.length;
    stats.value.open_tickets = assignedTickets.value.filter(t => (t.ticket_status || '').toUpperCase() === 'OPEN').length;
    stats.value.in_progress_tickets = assignedTickets.value.filter(t => {
      const s = (t.ticket_status || '').toUpperCase();
      return s === 'IN PROGRESS' || s === 'IN_PROGRESS';
    }).length;
    stats.value.resolved_tickets = assignedTickets.value.filter(t => (t.ticket_status || '').toUpperCase() === 'RESOLVED').length;
    stats.value.closed_tickets = assignedTickets.value.filter(t => (t.ticket_status || '').toUpperCase() === 'CLOSED').length;
  }

  // 4. Fetch tasks and ensure task metrics are populated
  try {
    const tasksRes = await fetchEngineerTasks();
    const tasks = Array.isArray(tasksRes?.tasks) ? tasksRes.tasks : (Array.isArray(tasksRes) ? tasksRes : []);
    if (tasks.length > 0 && (!stats.value.total_tasks || Number(stats.value.total_tasks) === 0)) {
      stats.value.total_tasks = tasks.length;
      stats.value.in_progress_tasks = tasks.filter(tk => {
        const s = (tk.task_status || '').toUpperCase();
        return s === 'IN PROGRESS' || s === 'IN_PROGRESS' || s === 'TODO' || s === 'NOT STARTED';
      }).length;
      stats.value.review_pending_tasks = tasks.filter(tk => {
        const s = (tk.task_status || '').toUpperCase();
        return s.includes('REVIEW') || s.includes('PENDING') || s.includes('VERIFICATION');
      }).length;
      stats.value.completed_tasks = tasks.filter(tk => {
        const s = (tk.task_status || '').toUpperCase();
        return s === 'COMPLETED' || s === 'ACCEPTED';
      }).length;
    }
  } catch (err) {
    console.error('Failed to load tasks for dashboard stats:', err);
  }
});

watch(() => route.query.status, (newStatus) => {
  if (!newStatus) {
    activeTicketFilter.value = null;
  } else {
    activeTicketFilter.value = newStatus.toUpperCase();
  }
});

// Navigate to ticket detail page
function openDetail(ticket) {
  router.push(`/engineer/tickets/${ticket.id}`);
}
</script>
