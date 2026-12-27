export type Tool = 'devin' | 'copilot' | 'bedrock';

export interface UsageEvent {
  event_id: string;
  tool: Tool;
  quantity: number;
  cost_usd: number;
  timestamp: string;
}

export interface ToolSummary {
  quantity: number;
  cost_usd: number;
  events: number;
}

export interface UsageSummary {
  developer_id: string;
  month: string;
  total_cost_usd: number;
  total_events: number;
  by_tool: Record<Tool, ToolSummary>;
  last_activity: string | null;
}

export interface EventList { items: UsageEvent[]; }
