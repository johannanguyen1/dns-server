<h1> Readme </h1>

<h2> Learning Goals </h2>

From this assignment, we aim to understand how DNS resolvers operate end-to-end (similarly to IP and TCP)! One learning goal is to understand the traversal of the resolution hierarchy: how a resolver starts at a root nameserver cluster, refers to a TLD nameserver, and arrives at an authoritative name server. As a stretch goal, we’d like to see how utilizing a cache improves performance by comparing our implementation with and without the caching logic. We want to understand caching semantics by implementing a cache that stores resolved records in accordance with their TTL. In general, we are super excited to point a real DNS at our implementation and see how it handles traffic, including but not conformed to: browser requests, system updates, and other background application requests. 



*See writeup and demo video included in repo*