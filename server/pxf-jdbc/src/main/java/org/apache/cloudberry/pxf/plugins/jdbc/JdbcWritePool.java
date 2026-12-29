package org.apache.cloudberry.pxf.plugins.jdbc;

/*
 * Licensed to the Apache Software Foundation (ASF) under one
 * or more contributor license agreements.  See the NOTICE file
 * distributed with this work for additional information
 * regarding copyright ownership.  The ASF licenses this file
 * to you under the Apache License, Version 2.0 (the
 * "License"); you may not use this file except in compliance
 * with the License.  You may obtain a copy of the License at
 *
 *   http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing,
 * software distributed under the License is distributed on an
 * "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
 * KIND, either express or implied.  See the License for the
 * specific language governing permissions and limitations
 * under the License.
 */

import java.sql.SQLException;
import java.util.concurrent.BlockingQueue;
import java.util.concurrent.Callable;
import java.util.concurrent.CompletableFuture;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.ExecutorCompletionService;
import java.util.concurrent.ExecutorService;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;
import java.util.concurrent.LinkedBlockingQueue;

/**
 * Limits the number of submitted JDBC writes per request. Only the producer
 * submits and collects batches, but cancellation can close the pool from another thread.
 */
final class JdbcWritePool implements AutoCloseable {
    private final int limit;
    private final ExecutorService executor;
    private final BlockingQueue<Future<SQLException>> completed = new LinkedBlockingQueue<>();
    private final ExecutorCompletionService<SQLException> writes;
    private int pending;

    JdbcWritePool(int poolSize) {
        limit = poolSize;
        executor = Executors.newFixedThreadPool(poolSize);
        writes = new ExecutorCompletionService<>(executor, completed);
    }

    void submit(Callable<SQLException> batch) throws Exception {
        // Collect any available errors before accepting more work. At capacity,
        // wait for whichever batch finishes first, regardless of submission order.
        while (pending > 0) {
            Future<SQLException> result = pending == limit ? writes.take() : writes.poll();
            if (result == null) {
                break;
            }
            checkResult(result);
        }
        writes.submit(batch);
        pending++;
    }

    void finish() throws Exception {
        while (pending > 0) {
            checkResult(writes.take());
        }
        executor.shutdown();
    }

    private void checkResult(Future<SQLException> result) throws Exception {
        pending--;
        try {
            SQLException error = result.get();
            if (error != null) {
                throw error;
            }
        } catch (ExecutionException e) {
            if (e.getCause() instanceof Exception cause) {
                throw cause;
            }
            throw e;
        }
    }

    @Override
    public void close() {
        if (executor.isShutdown()) {
            return;
        }
        executor.shutdownNow();
        // Wake a producer blocked in take() even if a driver ignores interruption.
        completed.offer(CompletableFuture.completedFuture(new SQLException("JDBC write cancelled")));
    }
}
