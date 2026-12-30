package org.apache.cloudberry.pxf.service.rest;

import com.google.common.base.Charsets;
import org.apache.cloudberry.pxf.api.model.RequestContext;
import org.apache.cloudberry.pxf.service.HttpHeaderDecoder;
import org.apache.cloudberry.pxf.service.RequestParser;
import org.apache.cloudberry.pxf.service.controller.ReadService;
import org.apache.cloudberry.pxf.service.controller.WriteService;
import org.junit.jupiter.api.Test;
import org.mockito.Mockito;
import org.springframework.beans.factory.annotation.Autowired;
import org.springframework.boot.context.properties.EnableConfigurationProperties;
import org.springframework.boot.test.context.TestConfiguration;
import org.springframework.boot.web.server.autoconfigure.ServerProperties;
import org.springframework.boot.webmvc.test.autoconfigure.WebMvcTest;
import org.springframework.context.annotation.Bean;
import org.springframework.test.context.bean.override.mockito.MockitoBean;
import org.springframework.test.web.servlet.MockMvc;
import org.springframework.test.web.servlet.ResultActions;
import org.springframework.util.MultiValueMap;

import java.io.IOException;

import static org.mockito.ArgumentMatchers.any;
import static org.mockito.ArgumentMatchers.eq;
import static org.mockito.ArgumentMatchers.same;
import static org.mockito.Mockito.when;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.get;
import static org.springframework.test.web.servlet.request.MockMvcRequestBuilders.post;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.content;
import static org.springframework.test.web.servlet.result.MockMvcResultMatchers.status;

@EnableConfigurationProperties(ServerProperties.class)
@WebMvcTest({PxfReadResource.class, PxfWriteResource.class})
public class PxfResourceIT {

    @Autowired
    private MockMvc mvc;

    @MockitoBean
    private RequestParser<MultiValueMap<String, String>> mockParser;

    @MockitoBean
    private WriteService mockWriteService;

    @MockitoBean
    private HttpHeaderDecoder mockHttpHeaderDecoder;

    private final RequestContext mockContext = Mockito.mock(RequestContext.class);

    @Test
    public void testReadEndpoint() throws Exception {
        when(mockParser.parseRequest(any(), eq(RequestContext.RequestType.READ_BRIDGE))).thenReturn(mockContext);

        ResultActions result = mvc.perform(get("/pxf/read")).andExpect(status().isOk());
        Thread.sleep(200);
        result.andExpect(content().string("Hello from read!"));
    }

    @Test
    public void testWriteEndpoint() throws Exception {
        when(mockParser.parseRequest(any(), eq(RequestContext.RequestType.WRITE_BRIDGE))).thenReturn(mockContext);
        when(mockWriteService.writeData(same(mockContext), any())).thenReturn("Hello from write!");

        mvc.perform(post("/pxf/write"))
                .andExpect(status().isOk())
                .andExpect(content().string("Hello from write!"));
    }

    @TestConfiguration
    static class PxfResourceTestConfiguration {
        @Bean
        ReadService createReadService() {
            return (ctx, out) -> {
                try {
                    out.write("Hello from read!".getBytes(Charsets.UTF_8));
                } catch (IOException e) {
                    e.printStackTrace();
                }
            };
        }
    }
}
