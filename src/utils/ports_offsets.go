package utils

/**
 * GOSSIP_OFFSET
 * This port is used to receive gossip messages from other servers
 */
const GOSSIP_OFFSET = 0

/**
 * REBALANCE_OFFSET
 * This port is used to send gossip messages to other servers
 */
const REBALANCE_ROUTER_OFFSET = 5
const REBALANCE_DEALER_OFFSET = 6
const SL_OUT_OFFSET = 2
const ROUTER_OUT_OFFSET = 3
const RCV_MERGED_READ = 4
const WRITE_HINTED = 7
